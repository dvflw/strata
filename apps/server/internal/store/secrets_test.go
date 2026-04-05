package store_test

import (
	"bytes"
	"context"
	"testing"
)

func setupSecretEnv(t *testing.T, db *testDB) (string, string, string) {
	t.Helper()
	ctx := context.Background()
	org, _ := db.Store.CreateOrganization(ctx, "Secret Org")
	proj, _ := db.Store.CreateProject(ctx, org.ID, "Secret Project")
	env, err := db.Store.CreateEnvironment(ctx, proj.ID, "production")
	if err != nil {
		t.Fatalf("CreateEnvironment failed: %v", err)
	}
	return org.ID, proj.ID, env.ID
}

func TestUpsertSecret(t *testing.T) {
	db := setupTestDB(t)
	defer db.Cleanup()

	ctx := context.Background()
	_, _, envID := setupSecretEnv(t, db)

	s1, err := db.Store.UpsertSecret(ctx, envID, "DB_URL", []byte("encrypted-v1"))
	if err != nil {
		t.Fatalf("UpsertSecret failed: %v", err)
	}
	if s1.Version != 1 {
		t.Errorf("expected version 1, got %d", s1.Version)
	}

	s2, err := db.Store.UpsertSecret(ctx, envID, "DB_URL", []byte("encrypted-v2"))
	if err != nil {
		t.Fatalf("UpsertSecret (update) failed: %v", err)
	}
	if s2.Version != 2 {
		t.Errorf("expected version 2, got %d", s2.Version)
	}
	if !bytes.Equal(s2.EncryptedValue, []byte("encrypted-v2")) {
		t.Errorf("expected updated encrypted value")
	}
}

func TestGetSecret(t *testing.T) {
	db := setupTestDB(t)
	defer db.Cleanup()

	ctx := context.Background()
	_, _, envID := setupSecretEnv(t, db)

	db.Store.UpsertSecret(ctx, envID, "API_KEY", []byte("secret-data")) //nolint:errcheck

	got, err := db.Store.GetSecret(ctx, envID, "API_KEY")
	if err != nil {
		t.Fatalf("GetSecret failed: %v", err)
	}
	if got.Key != "API_KEY" {
		t.Errorf("expected key 'API_KEY', got %q", got.Key)
	}
	if !bytes.Equal(got.EncryptedValue, []byte("secret-data")) {
		t.Error("encrypted value mismatch")
	}
}

func TestListSecrets(t *testing.T) {
	db := setupTestDB(t)
	defer db.Cleanup()

	ctx := context.Background()
	_, _, envID := setupSecretEnv(t, db)

	for _, key := range []string{"KEY_A", "KEY_B", "KEY_C"} {
		db.Store.UpsertSecret(ctx, envID, key, []byte("val")) //nolint:errcheck
	}

	secrets, err := db.Store.ListSecrets(ctx, envID)
	if err != nil {
		t.Fatalf("ListSecrets failed: %v", err)
	}
	if len(secrets) != 3 {
		t.Errorf("expected 3 secrets, got %d", len(secrets))
	}
}

func TestDeleteSecret(t *testing.T) {
	db := setupTestDB(t)
	defer db.Cleanup()

	ctx := context.Background()
	_, _, envID := setupSecretEnv(t, db)

	db.Store.UpsertSecret(ctx, envID, "TO_DELETE", []byte("val")) //nolint:errcheck

	if err := db.Store.DeleteSecret(ctx, envID, "TO_DELETE"); err != nil {
		t.Fatalf("DeleteSecret failed: %v", err)
	}

	_, err := db.Store.GetSecret(ctx, envID, "TO_DELETE")
	if err == nil {
		t.Error("expected error after deletion, got nil")
	}
}
