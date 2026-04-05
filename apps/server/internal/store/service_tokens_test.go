package store_test

import (
	"context"
	"testing"
	"time"
)

func setupTokenEnv(t *testing.T, db *testDB) string {
	t.Helper()
	ctx := context.Background()
	org, _ := db.Store.CreateOrganization(ctx, "Token Org")
	proj, _ := db.Store.CreateProject(ctx, org.ID, "Token Project")
	env, err := db.Store.CreateEnvironment(ctx, proj.ID, "production")
	if err != nil {
		t.Fatalf("CreateEnvironment failed: %v", err)
	}
	return env.ID
}

func TestCreateAndLookupServiceToken(t *testing.T) {
	db := setupTestDB(t)
	defer db.Cleanup()

	ctx := context.Background()
	envID := setupTokenEnv(t, db)

	token, err := db.Store.CreateServiceToken(ctx, envID, "hash-abc123", "CI Token", nil)
	if err != nil {
		t.Fatalf("CreateServiceToken failed: %v", err)
	}
	if token.ID == "" {
		t.Error("expected non-empty ID")
	}

	found, err := db.Store.LookupServiceToken(ctx, "hash-abc123")
	if err != nil {
		t.Fatalf("LookupServiceToken failed: %v", err)
	}
	if found.ID != token.ID {
		t.Errorf("expected ID %q, got %q", token.ID, found.ID)
	}
}

func TestLookupExpiredServiceToken(t *testing.T) {
	db := setupTestDB(t)
	defer db.Cleanup()

	ctx := context.Background()
	envID := setupTokenEnv(t, db)

	past := time.Now().Add(-1 * time.Hour)
	db.Store.CreateServiceToken(ctx, envID, "expired-hash", "Expired Token", &past) //nolint:errcheck

	_, err := db.Store.LookupServiceToken(ctx, "expired-hash")
	if err == nil {
		t.Error("expected error looking up expired token, got nil")
	}
}

func TestListServiceTokens(t *testing.T) {
	db := setupTestDB(t)
	defer db.Cleanup()

	ctx := context.Background()
	envID := setupTokenEnv(t, db)

	for i, hash := range []string{"hash-1", "hash-2"} {
		label := "Token"
		_ = i
		if _, err := db.Store.CreateServiceToken(ctx, envID, hash, label, nil); err != nil {
			t.Fatalf("CreateServiceToken failed: %v", err)
		}
	}

	tokens, err := db.Store.ListServiceTokens(ctx, envID)
	if err != nil {
		t.Fatalf("ListServiceTokens failed: %v", err)
	}
	if len(tokens) != 2 {
		t.Errorf("expected 2 tokens, got %d", len(tokens))
	}
}

func TestDeleteServiceToken(t *testing.T) {
	db := setupTestDB(t)
	defer db.Cleanup()

	ctx := context.Background()
	envID := setupTokenEnv(t, db)

	token, _ := db.Store.CreateServiceToken(ctx, envID, "hash-delete", "To Delete", nil)

	if err := db.Store.DeleteServiceToken(ctx, token.ID); err != nil {
		t.Fatalf("DeleteServiceToken failed: %v", err)
	}

	_, err := db.Store.LookupServiceToken(ctx, "hash-delete")
	if err == nil {
		t.Error("expected error after deletion, got nil")
	}
}
