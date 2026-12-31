package recoverytest

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/darkarmy-cyber/darkphish/config"
	"github.com/darkarmy-cyber/darkphish/internal/audit"
	"github.com/darkarmy-cyber/darkphish/models"
)

type recoverySummary struct {
	eventCount   int64
	firstEventID int64
	lastEventID  int64
	finalHash    string
	checkpointID int64
}

func summaryFromReport(report models.AuditVerification) recoverySummary {
	return recoverySummary{
		eventCount:   report.RecordCount,
		firstEventID: report.FirstEventID,
		lastEventID:  report.LastEventID,
		finalHash:    report.FinalHash,
		checkpointID: report.CheckpointID,
	}
}

func validateRestoredSummary(baseline, restored recoverySummary) error {
	if baseline.eventCount < 1 || baseline.firstEventID < 1 || baseline.lastEventID < baseline.firstEventID || baseline.finalHash == "" || baseline.checkpointID < 1 {
		return errors.New("recovery baseline is missing or incomplete")
	}
	if restored.eventCount != baseline.eventCount {
		return fmt.Errorf("event count mismatch: got %d want %d", restored.eventCount, baseline.eventCount)
	}
	if restored.firstEventID != baseline.firstEventID || restored.lastEventID != baseline.lastEventID {
		return fmt.Errorf("event ID range mismatch: got %d-%d want %d-%d", restored.firstEventID, restored.lastEventID, baseline.firstEventID, baseline.lastEventID)
	}
	if restored.finalHash != baseline.finalHash {
		return errors.New("final hash mismatch")
	}
	if restored.checkpointID != baseline.checkpointID {
		return fmt.Errorf("checkpoint mismatch: got %d want %d", restored.checkpointID, baseline.checkpointID)
	}
	return nil
}

func openRecoveryStore(t *testing.T) {
	t.Helper()
	conf := &config.Config{
		DBName:         "sqlite3",
		DBPath:         ":memory:",
		MigrationsPath: "../db/db_sqlite3/migrations/",
	}
	if err := models.Setup(conf); err != nil {
		t.Fatalf("open synthetic recovery store: %v", err)
	}
	t.Cleanup(func() {
		if err := models.Close(); err != nil {
			t.Errorf("close synthetic recovery store: %v", err)
		}
	})
}

func appendRecoveryEvents(t *testing.T, count int) {
	t.Helper()
	for i := 0; i < count; i++ {
		event := audit.Event{
			Timestamp:  time.Now().UTC().Add(time.Duration(i) * time.Millisecond),
			Actor:      "recovery-test",
			ActorType:  "recovery",
			Action:     "recovery.summary",
			TargetType: "audit",
			TargetID:   "synthetic",
			Result:     "success",
			RequestID:  "recovery-summary",
		}
		event.Metadata = "{}"
		if err := audit.AppendEvent(event); err != nil {
			t.Fatalf("append synthetic audit event: %v", err)
		}
	}
}

func createRecoveryCheckpoint(t *testing.T) audit.Checkpoint {
	t.Helper()
	checkpoint, err := models.CreateAuditCheckpoint()
	if err != nil {
		t.Fatalf("create synthetic checkpoint: %v", err)
	}
	return checkpoint
}

func verifyRecoveryChain(t *testing.T) models.AuditVerification {
	t.Helper()
	report, err := models.VerifyAuditChain()
	if err != nil {
		t.Fatalf("verify synthetic chain: %v", err)
	}
	return report
}

func TestRecoverySummaryMatchesBaseline(t *testing.T) {
	openRecoveryStore(t)
	appendRecoveryEvents(t, 3)
	checkpoint := createRecoveryCheckpoint(t)
	baseline := summaryFromReport(verifyRecoveryChain(t))
	if baseline.eventCount != 3 || baseline.firstEventID < 1 || baseline.lastEventID < baseline.firstEventID || baseline.finalHash == "" || baseline.checkpointID != checkpoint.ID {
		t.Fatalf("unexpected baseline summary: %+v", baseline)
	}
	restored := summaryFromReport(verifyRecoveryChain(t))
	if err := validateRestoredSummary(baseline, restored); err != nil {
		t.Fatalf("matching restored summary rejected: %v", err)
	}
}

func TestRecoverySummaryRejectsNewCheckpoint(t *testing.T) {
	openRecoveryStore(t)
	appendRecoveryEvents(t, 2)
	firstCheckpoint := createRecoveryCheckpoint(t)
	baseline := summaryFromReport(verifyRecoveryChain(t))
	appendRecoveryEvents(t, 1)
	secondCheckpoint := createRecoveryCheckpoint(t)
	restored := summaryFromReport(verifyRecoveryChain(t))
	if secondCheckpoint.ID == firstCheckpoint.ID {
		t.Fatalf("new checkpoint reused baseline checkpoint %d", firstCheckpoint.ID)
	}
	if err := validateRestoredSummary(baseline, restored); err == nil {
		t.Fatal("new checkpoint accepted by restore summary check")
	}
	// Prove the checkpoint field is checked even when the other fields match.
	checkpointOnly := baseline
	checkpointOnly.checkpointID = baseline.checkpointID + 1
	if err := validateRestoredSummary(baseline, checkpointOnly); err == nil {
		t.Fatal("checkpoint-only mismatch accepted")
	}
}

func TestRecoverySummaryRejectsMissingBaseline(t *testing.T) {
	openRecoveryStore(t)
	appendRecoveryEvents(t, 2)
	createRecoveryCheckpoint(t)
	restored := summaryFromReport(verifyRecoveryChain(t))
	if err := validateRestoredSummary(recoverySummary{}, restored); err == nil {
		t.Fatal("missing baseline accepted by restore summary check")
	}
}

func TestRecoverySummaryRejectsStaleBaseline(t *testing.T) {
	openRecoveryStore(t)
	appendRecoveryEvents(t, 2)
	createRecoveryCheckpoint(t)
	baseline := summaryFromReport(verifyRecoveryChain(t))
	appendRecoveryEvents(t, 1)
	restored := summaryFromReport(verifyRecoveryChain(t))
	if err := validateRestoredSummary(baseline, restored); err == nil {
		t.Fatal("stale baseline accepted by restore summary check")
	}
}

func TestRecoverySummaryRejectsFieldMismatch(t *testing.T) {
	openRecoveryStore(t)
	appendRecoveryEvents(t, 2)
	createRecoveryCheckpoint(t)
	baseline := summaryFromReport(verifyRecoveryChain(t))
	cases := []struct {
		name   string
		mutate func(*recoverySummary)
	}{
		{name: "event count", mutate: func(value *recoverySummary) { value.eventCount++ }},
		{name: "first event ID", mutate: func(value *recoverySummary) { value.firstEventID++ }},
		{name: "last event ID", mutate: func(value *recoverySummary) { value.lastEventID++ }},
		{name: "final hash", mutate: func(value *recoverySummary) { value.finalHash += "x" }},
		{name: "checkpoint ID", mutate: func(value *recoverySummary) { value.checkpointID++ }},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			restored := baseline
			testCase.mutate(&restored)
			if err := validateRestoredSummary(baseline, restored); err == nil {
				t.Fatalf("%s mismatch accepted", testCase.name)
			}
		})
	}
}
