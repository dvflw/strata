package store

import (
	"context"
	"fmt"

	"github.com/mikekenway/strata/apps/server/internal/model"
)

func (s *Store) AddMember(ctx context.Context, userID, projectID, roleID string) (model.Membership, error) {
	var m model.Membership
	err := s.pool.QueryRow(ctx,
		`WITH ins AS (
		   INSERT INTO memberships (user_id, project_id, role_id) VALUES ($1, $2, $3)
		   RETURNING id, user_id, project_id, role_id, created_at
		 )
		 SELECT ins.id, ins.user_id, ins.project_id, ins.role_id, r.name, ins.created_at
		 FROM ins JOIN roles r ON r.id = ins.role_id`,
		userID, projectID, roleID,
	).Scan(&m.ID, &m.UserID, &m.ProjectID, &m.RoleID, &m.RoleName, &m.CreatedAt)
	if err != nil {
		return model.Membership{}, fmt.Errorf("adding member: %w", err)
	}
	return m, nil
}

func (s *Store) ListMembers(ctx context.Context, projectID string) ([]model.Membership, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT m.id, m.user_id, m.project_id, m.role_id, r.name, m.created_at
		 FROM memberships m JOIN roles r ON r.id = m.role_id
		 WHERE m.project_id = $1
		 ORDER BY m.created_at ASC`,
		projectID,
	)
	if err != nil {
		return nil, fmt.Errorf("listing members: %w", err)
	}
	defer rows.Close()

	var members []model.Membership
	for rows.Next() {
		var m model.Membership
		if err := rows.Scan(&m.ID, &m.UserID, &m.ProjectID, &m.RoleID, &m.RoleName, &m.CreatedAt); err != nil {
			return nil, fmt.Errorf("scanning membership: %w", err)
		}
		members = append(members, m)
	}
	return members, rows.Err()
}

func (s *Store) GetMembership(ctx context.Context, userID, projectID string) (model.Membership, error) {
	var m model.Membership
	err := s.pool.QueryRow(ctx,
		`SELECT m.id, m.user_id, m.project_id, m.role_id, r.name, m.created_at
		 FROM memberships m JOIN roles r ON r.id = m.role_id
		 WHERE m.user_id = $1 AND m.project_id = $2`,
		userID, projectID,
	).Scan(&m.ID, &m.UserID, &m.ProjectID, &m.RoleID, &m.RoleName, &m.CreatedAt)
	if err != nil {
		return model.Membership{}, fmt.Errorf("getting membership: %w", err)
	}
	return m, nil
}

func (s *Store) UpdateMemberRole(ctx context.Context, userID, projectID, roleID string) (model.Membership, error) {
	var m model.Membership
	err := s.pool.QueryRow(ctx,
		`WITH upd AS (
		   UPDATE memberships SET role_id = $3
		   WHERE user_id = $1 AND project_id = $2
		   RETURNING id, user_id, project_id, role_id, created_at
		 )
		 SELECT upd.id, upd.user_id, upd.project_id, upd.role_id, r.name, upd.created_at
		 FROM upd JOIN roles r ON r.id = upd.role_id`,
		userID, projectID, roleID,
	).Scan(&m.ID, &m.UserID, &m.ProjectID, &m.RoleID, &m.RoleName, &m.CreatedAt)
	if err != nil {
		return model.Membership{}, fmt.Errorf("updating member role: %w", err)
	}
	return m, nil
}

func (s *Store) RemoveMember(ctx context.Context, userID, projectID string) error {
	_, err := s.pool.Exec(ctx,
		`DELETE FROM memberships WHERE user_id = $1 AND project_id = $2`,
		userID, projectID,
	)
	if err != nil {
		return fmt.Errorf("removing member: %w", err)
	}
	return nil
}

func (s *Store) SetEnvironmentAccess(ctx context.Context, membershipID, environmentID string, canWrite bool) (model.EnvironmentAccess, error) {
	var ea model.EnvironmentAccess
	err := s.pool.QueryRow(ctx,
		`INSERT INTO environment_access (membership_id, environment_id, can_write)
		 VALUES ($1, $2, $3)
		 ON CONFLICT (membership_id, environment_id) DO UPDATE
		   SET can_write = $3
		 RETURNING id, membership_id, environment_id, can_write`,
		membershipID, environmentID, canWrite,
	).Scan(&ea.ID, &ea.MembershipID, &ea.EnvironmentID, &ea.CanWrite)
	if err != nil {
		return model.EnvironmentAccess{}, fmt.Errorf("setting environment access: %w", err)
	}
	return ea, nil
}

func (s *Store) GetEnvironmentAccess(ctx context.Context, membershipID string) ([]model.EnvironmentAccess, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, membership_id, environment_id, can_write
		 FROM environment_access WHERE membership_id = $1`,
		membershipID,
	)
	if err != nil {
		return nil, fmt.Errorf("getting environment access: %w", err)
	}
	defer rows.Close()

	var accesses []model.EnvironmentAccess
	for rows.Next() {
		var ea model.EnvironmentAccess
		if err := rows.Scan(&ea.ID, &ea.MembershipID, &ea.EnvironmentID, &ea.CanWrite); err != nil {
			return nil, fmt.Errorf("scanning environment access: %w", err)
		}
		accesses = append(accesses, ea)
	}
	return accesses, rows.Err()
}

func (s *Store) CheckEnvironmentAccess(ctx context.Context, userID, environmentID string) (canRead, canWrite bool, err error) {
	var projectID string
	err = s.pool.QueryRow(ctx,
		`SELECT project_id FROM environments WHERE id = $1`,
		environmentID,
	).Scan(&projectID)
	if err != nil {
		return false, false, fmt.Errorf("looking up environment project: %w", err)
	}

	m, err := s.GetMembership(ctx, userID, projectID)
	if err != nil {
		return false, false, fmt.Errorf("getting membership for access check: %w", err)
	}

	if m.RoleName == "owner" || m.RoleName == "admin" {
		return true, true, nil
	}

	var ea model.EnvironmentAccess
	err = s.pool.QueryRow(ctx,
		`SELECT id, membership_id, environment_id, can_write
		 FROM environment_access WHERE membership_id = $1 AND environment_id = $2`,
		m.ID, environmentID,
	).Scan(&ea.ID, &ea.MembershipID, &ea.EnvironmentID, &ea.CanWrite)
	if err != nil {
		return false, false, nil
	}

	return true, ea.CanWrite, nil
}
