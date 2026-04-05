package store_test

import (
	"context"
	"testing"
	"time"
)

func createSessionTable(t *testing.T, db *testDB) {
	t.Helper()
	ctx := context.Background()
	_, err := db.Pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS session (
			id         TEXT PRIMARY KEY,
			"userId"   TEXT NOT NULL,
			token      TEXT NOT NULL UNIQUE,
			"expiresAt" TIMESTAMPTZ NOT NULL,
			"createdAt" TIMESTAMPTZ NOT NULL DEFAULT now(),
			"updatedAt" TIMESTAMPTZ NOT NULL DEFAULT now()
		)
	`)
	if err != nil {
		t.Fatalf("failed to create session table: %v", err)
	}
}

func TestLookupSession(t *testing.T) {
	db := setupTestDB(t)
	defer db.Cleanup()

	ctx := context.Background()
	createSessionTable(t, db)

	future := time.Now().Add(24 * time.Hour)
	_, err := db.Pool.Exec(ctx,
		`INSERT INTO session (id, "userId", token, "expiresAt") VALUES ($1, $2, $3, $4)`,
		"sess-1", "user-session-1", "valid-token", future,
	)
	if err != nil {
		t.Fatalf("inserting session failed: %v", err)
	}

	userID, err := db.Store.LookupSession(ctx, "valid-token")
	if err != nil {
		t.Fatalf("LookupSession failed: %v", err)
	}
	if userID != "user-session-1" {
		t.Errorf("expected userID 'user-session-1', got %q", userID)
	}
}

func TestLookupExpiredSession(t *testing.T) {
	db := setupTestDB(t)
	defer db.Cleanup()

	ctx := context.Background()
	createSessionTable(t, db)

	past := time.Now().Add(-1 * time.Hour)
	_, err := db.Pool.Exec(ctx,
		`INSERT INTO session (id, "userId", token, "expiresAt") VALUES ($1, $2, $3, $4)`,
		"sess-expired", "user-expired", "expired-token", past,
	)
	if err != nil {
		t.Fatalf("inserting expired session failed: %v", err)
	}

	_, err = db.Store.LookupSession(ctx, "expired-token")
	if err == nil {
		t.Error("expected error for expired session, got nil")
	}
}

func TestLookupNonexistentSession(t *testing.T) {
	db := setupTestDB(t)
	defer db.Cleanup()

	ctx := context.Background()
	createSessionTable(t, db)

	_, err := db.Store.LookupSession(ctx, "nonexistent-token")
	if err == nil {
		t.Error("expected error for nonexistent session, got nil")
	}
}
