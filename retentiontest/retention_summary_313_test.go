// Package retentiontest checks signed audit export summaries after retention.
package retentiontest

import (
	"encoding/json"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/darkarmy-cyber/darkphish/config"
	"github.com/darkarmy-cyber/darkphish/internal/audit"
	"github.com/darkarmy-cyber/darkphish/models"
)

type retentionSummaryFixture struct {
	ids      []int64
	anchorID int64
	content  []byte
	manifest audit.ExportManifest
}

func openRetentionSummaryFixture(t *testing.T) retentionSummaryFixture {
	t.Helper()
	conf := &config.Config{
		DBName:         "sqlite3",
		DBPath:         ":memory:",
		MigrationsPath: "../db/db_sqlite3/migrations/",
		DBMaxOpenConns: 1,
		DBMaxIdleConns: 1,
	}
	if err := models.Setup(conf); err != nil {
		t.Fatalf("open synthetic retention database: %v", err)
	}
	t.Cleanup(func() {
		if err := models.Close(); err != nil {
			t.Errorf("close synthetic retention database: %v", err)
		}
	})
	base := time.Now().UTC().Add(-24 * time.Hour).Truncate(time.Second)
	for i := 0; i < 5; i++ {
		err := audit.AppendEvent(audit.Event{
			Timestamp:  base.Add(time.Duration(i) * 2 * time.Minute),
			Actor:      "retention-summary",
			ActorType:  "retention",
			Action:     "retention.summary",
			TargetType: "audit",
			TargetID:   "summary",
			Result:     "success",
			RequestID:  "retention-summary",
		})
		if err != nil {
			t.Fatalf("append synthetic audit event %d: %v", i, err)
		}
	}
	events, total, err := audit.Query(audit.Filter{Action: "retention.summary", Page: 1, PerPage: 10})
	if err != nil {
		t.Fatalf("query synthetic audit events: %v", err)
	}
	if total != 5 || len(events) != 5 {
		t.Fatalf("synthetic audit events = total %d, returned %d; want 5", total, len(events))
	}
	ids := make([]int64, 0, len(events))
	for _, event := range events {
		ids = append(ids, event.ID)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	removed, err := audit.DeleteBefore(base.Add(3 * time.Minute))
	if err != nil {
		t.Fatalf("retire synthetic audit events: %v", err)
	}
	if removed != 2 {
		t.Fatalf("retired %d synthetic events, want 2", removed)
	}
	report, err := models.VerifyAuditChain()
	if err != nil {
		t.Fatalf("verify retained audit chain: %v", err)
	}
	if report.RecordCount != 3 || report.FirstEventID != ids[2] || report.LastEventID != ids[4] {
		t.Fatalf("retained chain summary = count %d, first %d, last %d; want 3, %d, %d",
			report.RecordCount, report.FirstEventID, report.LastEventID, ids[2], ids[4])
	}
	if report.CheckpointID == 0 {
		t.Fatal("retention anchor checkpoint is missing")
	}
	content, manifest, err := models.BuildAuditExport("0.34.0", "retention-summary")
	if err != nil {
		t.Fatalf("build signed audit export: %v", err)
	}
	return retentionSummaryFixture{ids: ids, anchorID: report.CheckpointID, content: content, manifest: manifest}
}

func TestRetentionSummary313RetainedExport(t *testing.T) {
	fixture := openRetentionSummaryFixture(t)
	if fixture.manifest.RecordCount != 3 {
		t.Fatalf("export record count = %d, want 3", fixture.manifest.RecordCount)
	}
	if fixture.manifest.FirstEventID != fixture.ids[2] || fixture.manifest.LastEventID != fixture.ids[4] {
		t.Fatalf("export event range = %d through %d, want %d through %d",
			fixture.manifest.FirstEventID, fixture.manifest.LastEventID, fixture.ids[2], fixture.ids[4])
	}
	if fixture.manifest.CheckpointReference == 0 {
		t.Fatal("export checkpoint reference is missing")
	}
	var events []audit.Event
	if err := json.Unmarshal(fixture.content, &events); err != nil {
		t.Fatalf("decode signed audit export: %v", err)
	}
	want := []int64{fixture.ids[2], fixture.ids[3], fixture.ids[4]}
	if len(events) != len(want) {
		t.Fatalf("decoded export records = %d, want %d", len(events), len(want))
	}
	for i, id := range want {
		if events[i].ID != id {
			t.Fatalf("decoded export record %d id = %d, want %d", i, events[i].ID, id)
		}
	}
	encoded, err := json.Marshal(fixture.manifest)
	if err != nil {
		t.Fatalf("encode signed export manifest: %v", err)
	}
	verified, err := models.VerifyAuditExport(fixture.content, encoded)
	if err != nil {
		t.Fatalf("verify signed export: %v", err)
	}
	if verified.RecordCount != 3 || verified.FirstEventID != fixture.ids[2] || verified.LastEventID != fixture.ids[4] {
		t.Fatalf("verified export summary = count %d, first %d, last %d; want 3, %d, %d",
			verified.RecordCount, verified.FirstEventID, verified.LastEventID, fixture.ids[2], fixture.ids[4])
	}
}

func TestRetentionSummary313RejectsStaleReferences(t *testing.T) {
	fixture := openRetentionSummaryFixture(t)
	signer := models.ActiveAuditSigner()
	if signer == nil {
		t.Fatal("active audit signer is unavailable")
	}
	t.Run("stale record count", func(t *testing.T) {
		stale := fixture.manifest
		stale.RecordCount = 4
		if err := signer.SignManifest(&stale); err != nil {
			t.Fatalf("sign stale count manifest: %v", err)
		}
		encoded, err := json.Marshal(stale)
		if err != nil {
			t.Fatalf("encode stale count manifest: %v", err)
		}
		_, err = models.VerifyAuditExport(fixture.content, encoded)
		if err == nil {
			t.Fatal("verification accepted a stale record count")
		}
		if !strings.Contains(err.Error(), "record count") {
			t.Fatalf("stale count error = %q, want record count mismatch", err)
		}
	})
	t.Run("stale retention anchor", func(t *testing.T) {
		stale := fixture.manifest
		stale.CheckpointReference = fixture.anchorID
		if err := signer.SignManifest(&stale); err != nil {
			t.Fatalf("sign stale anchor manifest: %v", err)
		}
		encoded, err := json.Marshal(stale)
		if err != nil {
			t.Fatalf("encode stale anchor manifest: %v", err)
		}
		_, err = models.VerifyAuditExport(fixture.content, encoded)
		if err == nil {
			t.Fatal("verification accepted a stale retention anchor")
		}
		if !strings.Contains(err.Error(), "checkpoint linkage") {
			t.Fatalf("stale anchor error = %q, want checkpoint linkage failure", err)
		}
	})
	t.Run("missing checkpoint reference", func(t *testing.T) {
		missing := fixture.manifest
		missing.CheckpointReference = fixture.manifest.CheckpointReference + 1000
		if err := signer.SignManifest(&missing); err != nil {
			t.Fatalf("sign missing checkpoint manifest: %v", err)
		}
		encoded, err := json.Marshal(missing)
		if err != nil {
			t.Fatalf("encode missing checkpoint manifest: %v", err)
		}
		_, err = models.VerifyAuditExport(fixture.content, encoded)
		if err == nil {
			t.Fatal("verification accepted a missing checkpoint reference")
		}
		if !strings.Contains(err.Error(), "missing") {
			t.Fatalf("missing checkpoint error = %q, want missing checkpoint failure", err)
		}
	})
}
