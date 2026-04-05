package store

import (
	"context"
	"fmt"

	"github.com/mikekenway/strata/apps/server/internal/model"
)

func (s *Store) GetRoleByName(ctx context.Context, name string) (model.Role, error) {
	var role model.Role
	err := s.pool.QueryRow(ctx,
		`SELECT id, name FROM roles WHERE name = $1`,
		name,
	).Scan(&role.ID, &role.Name)
	if err != nil {
		return model.Role{}, fmt.Errorf("getting role by name: %w", err)
	}
	return role, nil
}

func (s *Store) ListRoles(ctx context.Context) ([]model.Role, error) {
	rows, err := s.pool.Query(ctx, `SELECT id, name FROM roles ORDER BY name ASC`)
	if err != nil {
		return nil, fmt.Errorf("listing roles: %w", err)
	}
	defer rows.Close()

	var roles []model.Role
	for rows.Next() {
		var role model.Role
		if err := rows.Scan(&role.ID, &role.Name); err != nil {
			return nil, fmt.Errorf("scanning role: %w", err)
		}
		roles = append(roles, role)
	}
	return roles, rows.Err()
}
