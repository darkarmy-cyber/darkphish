package retentiontest

import (
	"bytes"
	"encoding/json"
	"errors"
	"reflect"
	"sort"
	"strconv"
	"testing"
	"time"

	"github.com/darkarmy-cyber/darkphish/config"
	"github.com/darkarmy-cyber/darkphish/internal/audit"
	"github.com/darkarmy-cyber/darkphish/models"
)

func startRetentionChain(t *testing.T) {
	t.Helper()
	conf := &config.Config{
		DBName:         "sqlite3",
		DBPath:         ":memory:",
		MigrationsPath: "../db/db_sqlite3/migrations/",
	}
	if err := models.Setup(conf); err != nil {
		t.Fatalf("open retention chain: %v", err)
	}
	t.Cleanup(func() {
		if err := models.Close(); err != nil {
			t.Errorf("close retention chain: %v", err)
		}
	})
}

func appendRetentionEvent(t *testing.T, index int, at time.Time) {
	t.Helper()
	event := audit.Event{
		Timestamp:  at,
		Actor:      "retention-test",
		ActorType:  "test",
		Action:     "retention.event." + strconv.Itoa(index),
		TargetType: "retention",
		TargetID:   strconv.Itoa(index),
		Result:     "success",
		RequestID:  "retention-request-" + strconv.Itoa(index),
	}
	event.Metadata = "{}"
	if err := audit.AppendEvent(event); err != nil {
		t.Fatalf("append retention event %d: %v", index, err)
	}
}

func retentionEvents(t *testing.T) []audit.Event {
	t.Helper()
	events, total, err := audit.Query(audit.Filter{Page: 1, PerPage: 500})
	if err != nil {
		t.Fatalf("query retention events: %v", err)
	}
	if int64(len(events)) != total {
		t.Fatalf("retention query returned %d of %d events", len(events), total)
	}
	sort.Slice(events, func(i, j int) bool { return events[i].ID < events[j].ID })
	return events
}

func TestRetentionSummary304PartialRetentionReport(t *testing.T) {
	startRetentionChain(t)
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	const totalEvents = 8
	const retiredEvents = 3
	for i := 0; i < totalEvents; i++ {
		appendRetentionEvent(t, i, base.Add(time.Duration(i)*time.Minute))
		if i == 3 {
			if _, err := models.CreateAuditCheckpoint(); err != nil {
				t.Fatalf("create midpoint checkpoint: %v", err)
			}
		}
	}
	removed, err := audit.DeleteBefore(base.Add(time.Duration(retiredEvents) * time.Minute))
	if err != nil {
		t.Fatalf("apply partial retention: %v", err)
	}
	if removed != retiredEvents {
		t.Fatalf("retired %d events, want %d", removed, retiredEvents)
	}
	retained := retentionEvents(t)
	if len(retained) != totalEvents-retiredEvents {
		t.Fatalf("retained %d events, want %d", len(retained), totalEvents-retiredEvents)
	}
	latest, err := models.CreateAuditCheckpoint()
	if err != nil {
		t.Fatalf("create latest checkpoint: %v", err)
	}
	last := retained[len(retained)-1]
	if latest.FirstEventID != retained[0].ID || latest.LastEventID != last.ID || latest.FinalHash != last.EventHash {
		t.Fatalf("latest checkpoint does not match retained tail: %+v", latest)
	}
	report, err := models.VerifyAuditChain()
	if err != nil {
		t.Fatalf("verify retained chain: %v", err)
	}
	if report.RecordCount != int64(len(retained)) || report.FirstEventID != retained[0].ID || report.LastEventID != last.ID || report.FinalHash != last.EventHash || report.CheckpointID != latest.ID {
		t.Fatalf("retained report mismatch: %+v", report)
	}
	again, err := models.VerifyAuditChain()
	if err != nil {
		t.Fatalf("re-verify retained chain: %v", err)
	}
	if again != report {
		t.Fatalf("report changed across read-only verification: %+v != %+v", again, report)
	}
	if after := retentionEvents(t); !reflect.DeepEqual(after, retained) {
		t.Fatalf("retained events changed across read-only verification")
	}
	latestAgain, err := models.CreateAuditCheckpoint()
	if err != nil {
		t.Fatalf("re-read latest checkpoint: %v", err)
	}
	if latestAgain.ID != latest.ID || latestAgain.FinalHash != latest.FinalHash || latestAgain.Signature != latest.Signature {
		t.Fatalf("latest checkpoint changed across read-only verification: %+v != %+v", latestAgain, latest)
	}
	if err := models.ActiveAuditSigner().VerifyCheckpoint(latest); err != nil {
		t.Fatalf("latest checkpoint signature: %v", err)
	}
}

func TestRetentionSummary304CorruptedEventRegression(t *testing.T) {
	startRetentionChain(t)
	base := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
	const eventCount = 3
	for i := 0; i < eventCount; i++ {
		appendRetentionEvent(t, i, base.Add(time.Duration(i)*time.Minute))
	}
	if _, err := models.CreateAuditCheckpoint(); err != nil {
		t.Fatalf("create checkpoint: %v", err)
	}
	content, manifest, err := models.BuildAuditExport("0.33.0", "retention-summary")
	if err != nil {
		t.Fatalf("build audit export: %v", err)
	}
	manifestContent, err := json.Marshal(manifest)
	if err != nil {
		t.Fatalf("encode audit manifest: %v", err)
	}
	if _, err := models.VerifyAuditExport(content, manifestContent); err != nil {
		t.Fatalf("verify intact audit export: %v", err)
	}
	tampered := append([]byte(nil), content...)
	marker := []byte("retention.event.0")
	index := bytes.Index(tampered, marker)
	if index < 0 {
		t.Fatalf("retention event missing from audit export")
	}
	tampered[index+len(marker)-1] = '9'
	if _, err := models.VerifyAuditExport(tampered, manifestContent); !errors.Is(err, audit.ErrBrokenChain) {
		t.Fatalf("corrupted event error = %v, want broken chain", err)
	}
	report, err := models.VerifyAuditChain()
	if err != nil {
		t.Fatalf("verify chain after export corruption: %v", err)
	}
	if report.RecordCount != eventCount || report.CheckpointID != manifest.CheckpointReference {
		t.Fatalf("chain report changed after export corruption: %+v", report)
	}
	events := retentionEvents(t)
	if len(events) != eventCount {
		t.Fatalf("stored event count changed after export corruption: %d", len(events))
	}
}
