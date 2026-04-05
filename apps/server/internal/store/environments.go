package store

import (
	"context"
	"fmt"

	"github.com/mikekenway/strata/apps/server/internal/model"
)

func (s *Store) CreateEnvironment(ctx context.Context, projectID, name string) (model.Environment, error) {
	var e model.Environment
	err := s.pool.QueryRow(ctx,
		`INSERT INTO environments (project_id, name) VALUES ($1, $2)
		 RETURNING id, project_id, name, created_at`,
		projectID, name,
	).Scan(&e.ID, &e.ProjectID, &e.Name, &e.CreatedAt)
	if err != nil {
		return model.Environment{}, fmt.Errorf("creating environment: %w", err)
	}
	return e, nil
}

func (s *Store) GetEnvironment(ctx context.Context, id string) (model.Environment, error) {
	var e model.Environment
	err := s.pool.QueryRow(ctx,
		`SELECT id, project_id, name, created_at FROM environments WHERE id = $1`,
		id,
	).Scan(&e.ID, &e.ProjectID, &e.Name, &e.CreatedAt)
	if err != nil {
		return model.Environment{}, fmt.Errorf("getting environment: %w", err)
	}
	return e, nil
}

func (s *Store) ListEnvironments(ctx context.Context, projectID string) ([]model.Environment, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, project_id, name, created_at FROM environments WHERE project_id = $1 ORDER BY created_at ASC`,
		projectID,
	)
	if err != nil {
		return nil, fmt.Errorf("listing environments: %w", err)
	}
	defer rows.Close()

	var envs []model.Environment
	for rows.Next() {
		var e model.Environment
		if err := rows.Scan(&e.ID, &e.ProjectID, &e.Name, &e.CreatedAt); err != nil {
			return nil, fmt.Errorf("scanning environment: %w", err)
		}
		envs = append(envs, e)
	}
	return envs, rows.Err()
}

func (s *Store) UpdateEnvironment(ctx context.Context, id, name string) (model.Environment, error) {
	var e model.Environment
	err := s.pool.QueryRow(ctx,
		`UPDATE environments SET name = $2 WHERE id = $1
		 RETURNING id, project_id, name, created_at`,
		id, name,
	).Scan(&e.ID, &e.ProjectID, &e.Name, &e.CreatedAt)
	if err != nil {
		return model.Environment{}, fmt.Errorf("updating environment: %w", err)
	}
	return e, nil
}

func (s *Store) DeleteEnvironment(ctx context.Context, id string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM environments WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("deleting environment: %w", err)
	}
	return nil
}
