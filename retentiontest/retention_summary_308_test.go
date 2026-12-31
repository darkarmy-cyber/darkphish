// Offline regression guards for the documented audit retention window.
package retentiontest

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/darkarmy-cyber/darkphish/config"
	"github.com/darkarmy-cyber/darkphish/internal/audit"
	"github.com/darkarmy-cyber/darkphish/models"
)

const auditDay = 24 * time.Hour

func openAuditRetention(t *testing.T, days int) {
	t.Helper()
	_ = models.Close()
	cfg := &config.Config{
		DBName:         "sqlite3",
		DBPath:         ":memory:",
		MigrationsPath: filepath.Join("..", "db", "db_sqlite3", "migrations"),
		Audit:          config.AuditConfig{RetentionDays: days},
	}
	if err := models.Setup(cfg); err != nil {
		t.Fatalf("setup audit retention store: %v", err)
	}
	t.Cleanup(func() { _ = models.Close() })
}

func appendAuditEvent(t *testing.T, action string, at time.Time) {
	t.Helper()
	event := audit.Event{
		Timestamp: at, Actor: "retention-test", ActorType: "user",
		Action: action, TargetType: "audit", TargetID: action,
		Result: "success", RequestID: action, AuthMethod: "test",
	}
	if err := audit.AppendEvent(event); err != nil {
		t.Fatalf("append %s: %v", action, err)
	}
}

func auditActionCount(t *testing.T, action string) int64 {
	t.Helper()
	_, total, err := audit.Query(audit.Filter{Action: action, Page: 1, PerPage: 10})
	if err != nil {
		t.Fatalf("query %s: %v", action, err)
	}
	return total
}

func auditActionTime(t *testing.T, action string) time.Time {
	t.Helper()
	events, total, err := audit.Query(audit.Filter{Action: action, Page: 1, PerPage: 10})
	if err != nil {
		t.Fatalf("query %s: %v", action, err)
	}
	if total != 1 || len(events) != 1 {
		t.Fatalf("expected one %s event, got total=%d len=%d", action, total, len(events))
	}
	return events[0].Timestamp
}

func TestRetentionAuditOneDayCutoff(t *testing.T) {
	openAuditRetention(t, 1)
	now := time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC)
	cutoff := now.Add(-auditDay)
	appendAuditEvent(t, "retention.old", cutoff.Add(-time.Hour))
	appendAuditEvent(t, "retention.edge", cutoff)
	appendAuditEvent(t, "retention.keep", cutoff.Add(time.Hour))

	values, removed, err := models.CleanupSecurityRetention(now)
	if err != nil {
		t.Fatalf("cleanup: %v", err)
	}
	if values != 0 {
		t.Fatalf("value purge count=%d want=0", values)
	}
	if removed != 1 {
		t.Fatalf("removed=%d want=1", removed)
	}
	if got := auditActionCount(t, "retention.old"); got != 0 {
		t.Fatalf("old event count=%d want=0", got)
	}
	if got := auditActionCount(t, "retention.edge"); got != 1 {
		t.Fatalf("edge event count=%d want=1", got)
	}
	if got := auditActionTime(t, "retention.edge"); !got.Equal(cutoff) {
		t.Fatalf("edge timestamp=%s want=%s", got, cutoff)
	}
	if got := auditActionCount(t, "retention.keep"); got != 1 {
		t.Fatalf("kept event count=%d want=1", got)
	}
}

func TestRetentionAuditDefaultWindow(t *testing.T) {
	openAuditRetention(t, 0)
	now := time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC)
	edge := now.Add(-365 * auditDay)
	appendAuditEvent(t, "retention.default-old", edge.Add(-auditDay))
	appendAuditEvent(t, "retention.default-edge", edge)

	values, removed, err := models.CleanupSecurityRetention(now)
	if err != nil {
		t.Fatalf("cleanup: %v", err)
	}
	if values != 0 {
		t.Fatalf("value purge count=%d want=0", values)
	}
	if removed != 1 {
		t.Fatalf("removed=%d want=1", removed)
	}
	if got := auditActionCount(t, "retention.default-old"); got != 0 {
		t.Fatalf("old default event count=%d want=0", got)
	}
	if got := auditActionCount(t, "retention.default-edge"); got != 1 {
		t.Fatalf("default edge event count=%d want=1", got)
	}
	if got := auditActionTime(t, "retention.default-edge"); !got.Equal(edge) {
		t.Fatalf("default edge timestamp=%s want=%s", got, edge)
	}
}

func TestRetentionAuditZeroDaysKeepsRecent(t *testing.T) {
	openAuditRetention(t, 0)
	now := time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC)
	recent := now.Add(-2 * auditDay)
	appendAuditEvent(t, "retention.recent", recent)

	values, removed, err := models.CleanupSecurityRetention(now)
	if err != nil {
		t.Fatalf("cleanup: %v", err)
	}
	if values != 0 {
		t.Fatalf("value purge count=%d want=0", values)
	}
	if removed != 0 {
		t.Fatalf("removed=%d want=0", removed)
	}
	if got := auditActionCount(t, "retention.recent"); got != 1 {
		t.Fatalf("recent event count=%d want=1", got)
	}
	if got := auditActionTime(t, "retention.recent"); !got.Equal(recent) {
		t.Fatalf("recent timestamp=%s want=%s", got, recent)
	}
}
