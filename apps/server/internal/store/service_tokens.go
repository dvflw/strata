package store

import (
	"context"
	"fmt"
	"time"

	"github.com/mikekenway/strata/apps/server/internal/model"
)

func (s *Store) CreateServiceToken(ctx context.Context, envID, tokenHash, label string, expiresAt *time.Time) (model.ServiceToken, error) {
	var t model.ServiceToken
	err := s.pool.QueryRow(ctx,
		`INSERT INTO service_tokens (environment_id, token_hash, label, expires_at)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id, environment_id, token_hash, label, expires_at, created_at`,
		envID, tokenHash, label, expiresAt,
	).Scan(&t.ID, &t.EnvironmentID, &t.TokenHash, &t.Label, &t.ExpiresAt, &t.CreatedAt)
	if err != nil {
		return model.ServiceToken{}, fmt.Errorf("creating service token: %w", err)
	}
	return t, nil
}

func (s *Store) LookupServiceToken(ctx context.Context, tokenHash string) (model.ServiceToken, error) {
	var t model.ServiceToken
	err := s.pool.QueryRow(ctx,
		`SELECT id, environment_id, token_hash, label, expires_at, created_at
		 FROM service_tokens
		 WHERE token_hash = $1 AND (expires_at IS NULL OR expires_at > now())`,
		tokenHash,
	).Scan(&t.ID, &t.EnvironmentID, &t.TokenHash, &t.Label, &t.ExpiresAt, &t.CreatedAt)
	if err != nil {
		return model.ServiceToken{}, fmt.Errorf("looking up service token: %w", err)
	}
	return t, nil
}

func (s *Store) ListServiceTokens(ctx context.Context, envID string) ([]model.ServiceToken, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, environment_id, token_hash, label, expires_at, created_at
		 FROM service_tokens WHERE environment_id = $1 ORDER BY created_at ASC`,
		envID,
	)
	if err != nil {
		return nil, fmt.Errorf("listing service tokens: %w", err)
	}
	defer rows.Close()

	var tokens []model.ServiceToken
	for rows.Next() {
		var t model.ServiceToken
		if err := rows.Scan(&t.ID, &t.EnvironmentID, &t.TokenHash, &t.Label, &t.ExpiresAt, &t.CreatedAt); err != nil {
			return nil, fmt.Errorf("scanning service token: %w", err)
		}
		tokens = append(tokens, t)
	}
	return tokens, rows.Err()
}

func (s *Store) DeleteServiceToken(ctx context.Context, id string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM service_tokens WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("deleting service token: %w", err)
	}
	return nil
}
