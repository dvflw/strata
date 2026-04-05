package store

import (
	"context"
	"fmt"

	"github.com/mikekenway/strata/apps/server/internal/model"
)

func (s *Store) CreateOrganization(ctx context.Context, name string) (model.Organization, error) {
	var org model.Organization
	err := s.pool.QueryRow(ctx,
		`INSERT INTO organizations (name) VALUES ($1)
		 RETURNING id, name, created_at, updated_at`,
		name,
	).Scan(&org.ID, &org.Name, &org.CreatedAt, &org.UpdatedAt)
	if err != nil {
		return model.Organization{}, fmt.Errorf("creating organization: %w", err)
	}
	return org, nil
}

func (s *Store) GetOrganization(ctx context.Context, id string) (model.Organization, error) {
	var org model.Organization
	err := s.pool.QueryRow(ctx,
		`SELECT id, name, created_at, updated_at FROM organizations WHERE id = $1`,
		id,
	).Scan(&org.ID, &org.Name, &org.CreatedAt, &org.UpdatedAt)
	if err != nil {
		return model.Organization{}, fmt.Errorf("getting organization: %w", err)
	}
	return org, nil
}

func (s *Store) ListOrganizations(ctx context.Context) ([]model.Organization, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, name, created_at, updated_at FROM organizations ORDER BY created_at ASC`,
	)
	if err != nil {
		return nil, fmt.Errorf("listing organizations: %w", err)
	}
	defer rows.Close()

	var orgs []model.Organization
	for rows.Next() {
		var org model.Organization
		if err := rows.Scan(&org.ID, &org.Name, &org.CreatedAt, &org.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scanning organization: %w", err)
		}
		orgs = append(orgs, org)
	}
	return orgs, rows.Err()
}
