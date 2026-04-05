package service

import (
	"context"
	"fmt"

	"github.com/mikekenway/strata/apps/server/internal/crypto"
	"github.com/mikekenway/strata/apps/server/internal/model"
)

type SecretStore interface {
	UpsertSecret(ctx context.Context, envID, key string, encrypted []byte) (model.SecretRow, error)
	GetSecret(ctx context.Context, envID, key string) (model.SecretRow, error)
	ListSecrets(ctx context.Context, envID string) ([]model.SecretRow, error)
	DeleteSecret(ctx context.Context, envID, key string) error
}

type Secrets struct {
	store     SecretStore
	encryptor *crypto.Encryptor
}

func NewSecrets(store SecretStore, encryptor *crypto.Encryptor) *Secrets {
	return &Secrets{store: store, encryptor: encryptor}
}

func (s *Secrets) SetSecret(ctx context.Context, envID, key, value string) error {
	encrypted, err := s.encryptor.Encrypt(envID, []byte(value))
	if err != nil {
		return fmt.Errorf("encrypting secret: %w", err)
	}
	_, err = s.store.UpsertSecret(ctx, envID, key, encrypted)
	return err
}

func (s *Secrets) GetSecret(ctx context.Context, envID, key string) (*model.Secret, error) {
	row, err := s.store.GetSecret(ctx, envID, key)
	if err != nil {
		return nil, err
	}
	plaintext, err := s.encryptor.Decrypt(envID, row.EncryptedValue)
	if err != nil {
		return nil, fmt.Errorf("decrypting secret: %w", err)
	}
	return &model.Secret{
		ID:            row.ID,
		EnvironmentID: row.EnvironmentID,
		Key:           row.Key,
		Value:         string(plaintext),
		Version:       row.Version,
		CreatedAt:     row.CreatedAt,
		UpdatedAt:     row.UpdatedAt,
	}, nil
}

func (s *Secrets) ListSecrets(ctx context.Context, envID string) ([]model.Secret, error) {
	rows, err := s.store.ListSecrets(ctx, envID)
	if err != nil {
		return nil, err
	}
	secrets := make([]model.Secret, 0, len(rows))
	for _, row := range rows {
		plaintext, err := s.encryptor.Decrypt(envID, row.EncryptedValue)
		if err != nil {
			return nil, fmt.Errorf("decrypting secret %q: %w", row.Key, err)
		}
		secrets = append(secrets, model.Secret{
			ID:            row.ID,
			EnvironmentID: row.EnvironmentID,
			Key:           row.Key,
			Value:         string(plaintext),
			Version:       row.Version,
			CreatedAt:     row.CreatedAt,
			UpdatedAt:     row.UpdatedAt,
		})
	}
	return secrets, nil
}

func (s *Secrets) DeleteSecret(ctx context.Context, envID, key string) error {
	return s.store.DeleteSecret(ctx, envID, key)
}
