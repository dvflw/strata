package store_test

import (
	"context"
	"testing"
	"time"

	"github.com/mikekenway/strata/apps/server/internal/store"
)

func TestWriteAndQueryAuditLog(t *testing.T) {
	db := setupTestDB(t)
	defer db.Cleanup()

	ctx := context.Background()

	userID := "user-audit-1"
	entry := store.AuditLogEntry{
		UserID:       &userID,
		Action:       "secret.read",
		ResourceType: "secret",
		ResourceID:   "00000000-0000-0000-0000-000000000001",
		IPAddress:    "127.0.0.1",
	}

	written, err := db.Store.WriteAuditLog(ctx, entry)
	if err != nil {
		t.Fatalf("WriteAuditLog failed: %v", err)
	}
	if written.ID == "" {
		t.Error("expected non-empty ID")
	}
	if written.Action != "secret.read" {
		t.Errorf("expected action 'secret.read', got %q", written.Action)
	}

	entries, err := db.Store.QueryAuditLog(ctx, store.AuditQuery{
		UserID: &userID,
		Limit:  10,
	})
	if err != nil {
		t.Fatalf("QueryAuditLog failed: %v", err)
	}
	if len(entries) != 1 {
		t.Errorf("expected 1 entry, got %d", len(entries))
	}
}

func TestQueryAuditLogFilters(t *testing.T) {
	db := setupTestDB(t)
	defer db.Cleanup()

	ctx := context.Background()

	userA := "user-filter-a"
	userB := "user-filter-b"

	for _, e := range []store.AuditLogEntry{
		{UserID: &userA, Action: "secret.write", ResourceType: "secret", ResourceID: "00000000-0000-0000-0000-000000000002", IPAddress: "10.0.0.1"},
		{UserID: &userB, Action: "secret.read", ResourceType: "secret", ResourceID: "00000000-0000-0000-0000-000000000003", IPAddress: "10.0.0.2"},
		{UserID: &userA, Action: "env.create", ResourceType: "environment", ResourceID: "00000000-0000-0000-0000-000000000004", IPAddress: "10.0.0.1"},
	} {
		if _, err := db.Store.WriteAuditLog(ctx, e); err != nil {
			t.Fatalf("WriteAuditLog failed: %v", err)
		}
	}

	action := "secret.write"
	entries, err := db.Store.QueryAuditLog(ctx, store.AuditQuery{
		UserID: &userA,
		Action: &action,
		Limit:  10,
	})
	if err != nil {
		t.Fatalf("QueryAuditLog with filters failed: %v", err)
	}
	if len(entries) != 1 {
		t.Errorf("expected 1 filtered entry, got %d", len(entries))
	}

	since := time.Now().Add(-1 * time.Minute)
	all, err := db.Store.QueryAuditLog(ctx, store.AuditQuery{
		UserID: &userA,
		Since:  &since,
		Limit:  10,
	})
	if err != nil {
		t.Fatalf("QueryAuditLog with since filter failed: %v", err)
	}
	if len(all) != 2 {
		t.Errorf("expected 2 entries for userA, got %d", len(all))
	}
}
