package service_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/mikekenway/strata/apps/server/internal/crypto"
	"github.com/mikekenway/strata/apps/server/internal/model"
	"github.com/mikekenway/strata/apps/server/internal/service"
)

type mockSecretStore struct {
	rows map[string]model.SecretRow
}

func newMockSecretStore() *mockSecretStore {
	return &mockSecretStore{rows: make(map[string]model.SecretRow)}
}

func storeKey(envID, key string) string {
	return envID + ":" + key
}

func (m *mockSecretStore) UpsertSecret(_ context.Context, envID, key string, encrypted []byte) (model.SecretRow, error) {
	k := storeKey(envID, key)
	existing, ok := m.rows[k]
	version := 1
	createdAt := time.Now()
	if ok {
		version = existing.Version + 1
		createdAt = existing.CreatedAt
	}
	row := model.SecretRow{
		ID:             fmt.Sprintf("id-%s-%s", envID, key),
		EnvironmentID:  envID,
		Key:            key,
		EncryptedValue: encrypted,
		Version:        version,
		CreatedAt:      createdAt,
		UpdatedAt:      time.Now(),
	}
	m.rows[k] = row
	return row, nil
}

func (m *mockSecretStore) GetSecret(_ context.Context, envID, key string) (model.SecretRow, error) {
	row, ok := m.rows[storeKey(envID, key)]
	if !ok {
		return model.SecretRow{}, fmt.Errorf("secret not found")
	}
	return row, nil
}

func (m *mockSecretStore) ListSecrets(_ context.Context, envID string) ([]model.SecretRow, error) {
	var result []model.SecretRow
	for _, row := range m.rows {
		if row.EnvironmentID == envID {
			result = append(result, row)
		}
	}
	return result, nil
}

func (m *mockSecretStore) DeleteSecret(_ context.Context, envID, key string) error {
	delete(m.rows, storeKey(envID, key))
	return nil
}

func newTestSecrets() *service.Secrets {
	testMasterKey := []byte("0123456789abcdef0123456789abcdef")
	enc := crypto.New(testMasterKey)
	store := newMockSecretStore()
	return service.NewSecrets(store, enc)
}

func TestSetAndGetSecret(t *testing.T) {
	svc := newTestSecrets()
	ctx := context.Background()
	envID := "env-001"

	if err := svc.SetSecret(ctx, envID, "DATABASE_URL", "postgres://localhost/mydb"); err != nil {
		t.Fatalf("SetSecret failed: %v", err)
	}

	secret, err := svc.GetSecret(ctx, envID, "DATABASE_URL")
	if err != nil {
		t.Fatalf("GetSecret failed: %v", err)
	}
	if secret.Value != "postgres://localhost/mydb" {
		t.Errorf("expected value 'postgres://localhost/mydb', got %q", secret.Value)
	}
	if secret.Key != "DATABASE_URL" {
		t.Errorf("expected key 'DATABASE_URL', got %q", secret.Key)
	}
	if secret.EnvironmentID != envID {
		t.Errorf("expected envID %q, got %q", envID, secret.EnvironmentID)
	}
}

func TestListSecrets(t *testing.T) {
	testMasterKey := []byte("0123456789abcdef0123456789abcdef")
	enc := crypto.New(testMasterKey)
	store := newMockSecretStore()
	svc := service.NewSecrets(store, enc)

	ctx := context.Background()
	envID := "env-002"

	if err := svc.SetSecret(ctx, envID, "API_KEY", "secret-api-key"); err != nil {
		t.Fatalf("SetSecret API_KEY failed: %v", err)
	}
	if err := svc.SetSecret(ctx, envID, "SECRET_TOKEN", "my-secret-token"); err != nil {
		t.Fatalf("SetSecret SECRET_TOKEN failed: %v", err)
	}

	secrets, err := svc.ListSecrets(ctx, envID)
	if err != nil {
		t.Fatalf("ListSecrets failed: %v", err)
	}
	if len(secrets) != 2 {
		t.Fatalf("expected 2 secrets, got %d", len(secrets))
	}

	byKey := make(map[string]string)
	for _, s := range secrets {
		byKey[s.Key] = s.Value
	}

	if byKey["API_KEY"] != "secret-api-key" {
		t.Errorf("expected API_KEY='secret-api-key', got %q", byKey["API_KEY"])
	}
	if byKey["SECRET_TOKEN"] != "my-secret-token" {
		t.Errorf("expected SECRET_TOKEN='my-secret-token', got %q", byKey["SECRET_TOKEN"])
	}
}
