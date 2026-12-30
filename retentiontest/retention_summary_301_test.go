package retentiontest

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/darkarmy-cyber/darkphish/config"
	"github.com/darkarmy-cyber/darkphish/internal/audit"
	"github.com/darkarmy-cyber/darkphish/internal/persistence"
	"github.com/darkarmy-cyber/darkphish/models"
	"gorm.io/gorm"
)

const chainID = audit.DefaultChainID

type store struct {
	fixture *gorm.DB
	signer  *audit.SigningKeyring
}

func openStore(t *testing.T) *store {
	t.Helper()
	_, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	seed := "hex:" + hex.EncodeToString(private.Seed())
	keyID := "retention-test"
	conf := &config.Config{
		DBName: "sqlite3", DBPath: filepath.Join(t.TempDir(), "retention.db"),
		MigrationsPath: "../db/db_sqlite3/migrations", BootstrapDirectory: t.TempDir(),
		Audit: config.AuditConfig{ActiveSigningKeyID: keyID, SigningKeys: map[string]string{keyID: seed}},
	}
	if err := models.Setup(conf); err != nil {
		t.Fatalf("models setup: %v", err)
	}
	t.Cleanup(func() { _ = models.Close() })
	fixture, err := persistence.Open(conf)
	if err != nil {
		t.Fatalf("open fixture: %v", err)
	}
	t.Cleanup(func() {
		if connection, err := fixture.DB(); err == nil {
			_ = connection.Close()
		}
	})
	signer, err := audit.NewSigningKeyring(keyID, map[string]string{keyID: seed})
	if err != nil {
		t.Fatal(err)
	}
	return &store{fixture: fixture, signer: signer}
}

func appendEvent(t *testing.T, action string, at time.Time) {
	t.Helper()
	err := audit.AppendEvent(audit.Event{
		Timestamp: at, Actor: "retention-test", ActorType: "test", Action: action,
		TargetType: "audit", TargetID: action, Result: "success",
		RequestID: "request-" + action,
	})
	if err != nil {
		t.Fatalf("append %s: %v", action, err)
	}
}

func queryEvents(t *testing.T) []audit.Event {
	t.Helper()
	events, total, err := audit.Query(audit.Filter{PerPage: 100})
	if err != nil {
		t.Fatal(err)
	}
	if int64(len(events)) != total {
		t.Fatalf("query returned %d of %d", len(events), total)
	}
	for i, j := 0, len(events)-1; i < j; i, j = i+1, j-1 {
		events[i], events[j] = events[j], events[i]
	}
	return events
}

func digest(label string) string {
	sum := sha256.Sum256([]byte(label))
	return hex.EncodeToString(sum[:])
}

func (s *store) anchor(t *testing.T) audit.Checkpoint {
	t.Helper()
	var value audit.Checkpoint
	if err := s.fixture.Table("audit_checkpoints").Order("last_sequence DESC").First(&value).Error; err != nil {
		t.Fatal(err)
	}
	return value
}

func (s *store) addAnchor(t *testing.T, sequence int64, hash string) audit.Checkpoint {
	t.Helper()
	value := audit.Checkpoint{
		FormatVersion: audit.CheckpointFormatVersion, ChainID: chainID,
		FirstSequence: 1, LastSequence: sequence, FirstEventID: 1, LastEventID: sequence,
		FinalHash: hash, CreatedAt: time.Now().UTC().Truncate(time.Microsecond),
	}
	if err := s.signer.SignCheckpoint(&value); err != nil {
		t.Fatal(err)
	}
	if err := s.fixture.Table("audit_checkpoints").Create(&value).Error; err != nil {
		t.Fatal(err)
	}
	return value
}

func (s *store) setRetainedHead(t *testing.T, sequence int64, hash string) {
	t.Helper()
	values := map[string]interface{}{
		"chain_sequence": sequence, "event_id": sequence, "event_hash": hash,
		"retired_sequence": sequence, "initialized": true,
	}
	if err := s.fixture.Table("audit_chain_heads").Where("chain_id=?", chainID).Updates(values).Error; err != nil {
		t.Fatal(err)
	}
}

func assertBroken(t *testing.T, report models.AuditVerification, err error) {
	t.Helper()
	if !errors.Is(err, audit.ErrBrokenChain) {
		t.Fatalf("want broken chain, got %v", err)
	}
	if report != (models.AuditVerification{}) {
		t.Fatalf("partial summary: %+v", report)
	}
}

func expectBroken(t *testing.T, prepare func(*store)) {
	t.Helper()
	s := openStore(t)
	prepare(s)
	report, err := models.VerifyAuditChain()
	assertBroken(t, report, err)
}

func TestRetentionFullSummaryRegression(t *testing.T) {
	s := openStore(t)
	base := time.Now().UTC().Add(-time.Hour)
	for i := range 3 {
		appendEvent(t, fmt.Sprintf("f%d", i), base.Add(time.Duration(i)*time.Second))
	}
	events := queryEvents(t)
	if len(events) != 3 {
		t.Fatalf("events=%d want=3", len(events))
	}
	retained := events[2].EventHash
	deleted, err := audit.DeleteBefore(events[2].Timestamp.Add(time.Second))
	if err != nil || deleted != 3 {
		t.Fatalf("retention deleted=%d err=%v", deleted, err)
	}
	anchor := s.anchor(t)
	report, err := models.VerifyAuditChain()
	if err != nil {
		t.Fatalf("verify after full retention: %v", err)
	}
	if report.RecordCount != 0 || report.FirstEventID != 0 || report.LastEventID != 0 {
		t.Fatalf("zero-count report mismatch: %+v", report)
	}
	if report.FinalHash != retained {
		t.Fatalf("final hash %q want retained %q", report.FinalHash, retained)
	}
	if report.CheckpointID != anchor.ID {
		t.Fatalf("checkpoint %d want anchor %d", report.CheckpointID, anchor.ID)
	}
	if anchor.FinalHash != retained {
		t.Fatalf("anchor hash %q want retained %q", anchor.FinalHash, retained)
	}
	if err := s.signer.VerifyCheckpoint(anchor); err != nil {
		t.Fatalf("anchor signature: %v", err)
	}
	again, err := models.VerifyAuditChain()
	if err != nil || again != report {
		t.Fatalf("summary is not read-only: %+v err=%v", again, err)
	}
	if left := queryEvents(t); len(left) != 0 {
		t.Fatalf("retained events remain: %d", len(left))
	}
}

func TestRetentionFreshBoundarySummary(t *testing.T) {
	s := openStore(t)
	base := time.Now().UTC().Add(-time.Hour)
	for i := range 3 {
		appendEvent(t, fmt.Sprintf("b%d", i), base.Add(time.Duration(i)*time.Second))
	}
	events := queryEvents(t)
	if len(events) != 3 {
		t.Fatalf("events=%d want=3", len(events))
	}
	deleted, err := audit.DeleteBefore(events[1].Timestamp)
	if err != nil || deleted != 1 {
		t.Fatalf("boundary deleted=%d err=%v", deleted, err)
	}
	anchor := s.anchor(t)
	report, err := models.VerifyAuditChain()
	if err != nil {
		t.Fatalf("verify at boundary: %v", err)
	}
	if report.RecordCount != 2 || report.FirstEventID != events[1].ID || report.LastEventID != events[2].ID {
		t.Fatalf("boundary report mismatch: %+v", report)
	}
	if report.FinalHash != events[2].EventHash || report.CheckpointID != anchor.ID {
		t.Fatalf("boundary anchor mismatch: %+v", report)
	}
	if anchor.FinalHash != events[0].EventHash || events[1].PreviousHash != events[0].EventHash {
		t.Fatalf("stale boundary anchor: %+v", anchor)
	}
	if err := s.signer.VerifyCheckpoint(anchor); err != nil {
		t.Fatalf("boundary anchor signature: %v", err)
	}
}

func TestRetentionMissingAnchorFails(t *testing.T) {
	expectBroken(t, func(s *store) { s.setRetainedHead(t, 2, digest("two")) })
}

func TestRetentionStaleAnchorFails(t *testing.T) {
	expectBroken(t, func(s *store) {
		s.addAnchor(t, 2, digest("two"))
		s.setRetainedHead(t, 3, digest("three"))
	})
}

func TestRetentionMismatchedAnchorFails(t *testing.T) {
	expectBroken(t, func(s *store) {
		s.addAnchor(t, 3, digest("other"))
		s.setRetainedHead(t, 3, digest("three"))
	})
}

func TestRetentionOrphanCheckpointFails(t *testing.T) {
	expectBroken(t, func(s *store) {
		s.addAnchor(t, 3, digest("three"))
		s.addAnchor(t, 4, digest("four"))
		s.setRetainedHead(t, 3, digest("three"))
	})
}
