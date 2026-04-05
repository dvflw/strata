package store

import (
	"context"
	"fmt"

	"github.com/mikekenway/strata/apps/server/internal/model"
)

func (s *Store) UpsertSecret(ctx context.Context, envID, key string, encryptedValue []byte) (model.SecretRow, error) {
	var row model.SecretRow
	err := s.pool.QueryRow(ctx,
		`INSERT INTO secrets (environment_id, key, encrypted_value)
		 VALUES ($1, $2, $3)
		 ON CONFLICT (environment_id, key) DO UPDATE
		   SET encrypted_value = $3,
		       version = secrets.version + 1,
		       updated_at = now()
		 RETURNING id, environment_id, key, encrypted_value, version, created_at, updated_at`,
		envID, key, encryptedValue,
	).Scan(&row.ID, &row.EnvironmentID, &row.Key, &row.EncryptedValue, &row.Version, &row.CreatedAt, &row.UpdatedAt)
	if err != nil {
		return model.SecretRow{}, fmt.Errorf("upserting secret: %w", err)
	}
	return row, nil
}

func (s *Store) GetSecret(ctx context.Context, envID, key string) (model.SecretRow, error) {
	var row model.SecretRow
	err := s.pool.QueryRow(ctx,
		`SELECT id, environment_id, key, encrypted_value, version, created_at, updated_at
		 FROM secrets WHERE environment_id = $1 AND key = $2`,
		envID, key,
	).Scan(&row.ID, &row.EnvironmentID, &row.Key, &row.EncryptedValue, &row.Version, &row.CreatedAt, &row.UpdatedAt)
	if err != nil {
		return model.SecretRow{}, fmt.Errorf("getting secret: %w", err)
	}
	return row, nil
}

func (s *Store) ListSecrets(ctx context.Context, envID string) ([]model.SecretRow, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, environment_id, key, encrypted_value, version, created_at, updated_at
		 FROM secrets WHERE environment_id = $1 ORDER BY key ASC`,
		envID,
	)
	if err != nil {
		return nil, fmt.Errorf("listing secrets: %w", err)
	}
	defer rows.Close()

	var secrets []model.SecretRow
	for rows.Next() {
		var row model.SecretRow
		if err := rows.Scan(&row.ID, &row.EnvironmentID, &row.Key, &row.EncryptedValue, &row.Version, &row.CreatedAt, &row.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scanning secret: %w", err)
		}
		secrets = append(secrets, row)
	}
	return secrets, rows.Err()
}

func (s *Store) DeleteSecret(ctx context.Context, envID, key string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM secrets WHERE environment_id = $1 AND key = $2`, envID, key)
	if err != nil {
		return fmt.Errorf("deleting secret: %w", err)
	}
	return nil
}
