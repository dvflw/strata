package store

import (
	"context"
	"fmt"

	"github.com/mikekenway/strata/apps/server/internal/model"
)

func (s *Store) CreateOIDCPolicy(ctx context.Context, envID, issuer, subjectPattern string) (model.OIDCPolicy, error) {
	var p model.OIDCPolicy
	err := s.pool.QueryRow(ctx,
		`INSERT INTO oidc_policies (environment_id, issuer, subject_pattern)
		 VALUES ($1, $2, $3)
		 RETURNING id, environment_id, issuer, subject_pattern, created_at`,
		envID, issuer, subjectPattern,
	).Scan(&p.ID, &p.EnvironmentID, &p.Issuer, &p.SubjectPattern, &p.CreatedAt)
	if err != nil {
		return model.OIDCPolicy{}, fmt.Errorf("creating oidc policy: %w", err)
	}
	return p, nil
}

func (s *Store) ListOIDCPolicies(ctx context.Context, envID string) ([]model.OIDCPolicy, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, environment_id, issuer, subject_pattern, created_at
		 FROM oidc_policies WHERE environment_id = $1 ORDER BY created_at ASC`,
		envID,
	)
	if err != nil {
		return nil, fmt.Errorf("listing oidc policies: %w", err)
	}
	defer rows.Close()

	var policies []model.OIDCPolicy
	for rows.Next() {
		var p model.OIDCPolicy
		if err := rows.Scan(&p.ID, &p.EnvironmentID, &p.Issuer, &p.SubjectPattern, &p.CreatedAt); err != nil {
			return nil, fmt.Errorf("scanning oidc policy: %w", err)
		}
		policies = append(policies, p)
	}
	return policies, rows.Err()
}

func (s *Store) MatchOIDCPolicy(ctx context.Context, envID, issuer, subject string) (model.OIDCPolicy, error) {
	var p model.OIDCPolicy
	err := s.pool.QueryRow(ctx,
		`SELECT id, environment_id, issuer, subject_pattern, created_at
		 FROM oidc_policies
		 WHERE environment_id = $1 AND issuer = $2 AND $3 LIKE subject_pattern
		 LIMIT 1`,
		envID, issuer, subject,
	).Scan(&p.ID, &p.EnvironmentID, &p.Issuer, &p.SubjectPattern, &p.CreatedAt)
	if err != nil {
		return model.OIDCPolicy{}, fmt.Errorf("matching oidc policy: %w", err)
	}
	return p, nil
}

func (s *Store) DeleteOIDCPolicy(ctx context.Context, id string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM oidc_policies WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("deleting oidc policy: %w", err)
	}
	return nil
}
