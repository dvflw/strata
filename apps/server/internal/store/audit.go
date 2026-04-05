package store

import (
	"context"
	"fmt"
	"time"

	"github.com/mikekenway/strata/apps/server/internal/model"
)

type AuditLogEntry struct {
	UserID         *string
	ServiceTokenID *string
	Action         string
	ResourceType   string
	ResourceID     string
	Metadata       any
	IPAddress      string
}

type AuditQuery struct {
	UserID       *string
	Action       *string
	ResourceType *string
	ResourceID   *string
	Since        *time.Time
	Until        *time.Time
	Cursor       *time.Time
	Limit        int
}

func (s *Store) WriteAuditLog(ctx context.Context, entry AuditLogEntry) (model.AuditEntry, error) {
	var e model.AuditEntry
	err := s.pool.QueryRow(ctx,
		`INSERT INTO audit_log (user_id, service_token_id, action, resource_type, resource_id, metadata, ip_address)
		 VALUES ($1, $2, $3, $4, $5, $6, $7::inet)
		 RETURNING id, user_id, service_token_id, action, resource_type, resource_id, metadata, host(ip_address), created_at`,
		entry.UserID, entry.ServiceTokenID, entry.Action, entry.ResourceType, entry.ResourceID, entry.Metadata, entry.IPAddress,
	).Scan(&e.ID, &e.UserID, &e.ServiceTokenID, &e.Action, &e.ResourceType, &e.ResourceID, &e.Metadata, &e.IPAddress, &e.CreatedAt)
	if err != nil {
		return model.AuditEntry{}, fmt.Errorf("writing audit log: %w", err)
	}
	return e, nil
}

func (s *Store) QueryAuditLog(ctx context.Context, q AuditQuery) ([]model.AuditEntry, error) {
	where := []string{"1=1"}
	args := []any{}
	n := 1

	if q.UserID != nil {
		where = append(where, fmt.Sprintf("user_id = $%d", n))
		args = append(args, *q.UserID)
		n++
	}
	if q.Action != nil {
		where = append(where, fmt.Sprintf("action = $%d", n))
		args = append(args, *q.Action)
		n++
	}
	if q.ResourceType != nil {
		where = append(where, fmt.Sprintf("resource_type = $%d", n))
		args = append(args, *q.ResourceType)
		n++
	}
	if q.ResourceID != nil {
		where = append(where, fmt.Sprintf("resource_id = $%d", n))
		args = append(args, *q.ResourceID)
		n++
	}
	if q.Since != nil {
		where = append(where, fmt.Sprintf("created_at >= $%d", n))
		args = append(args, *q.Since)
		n++
	}
	if q.Until != nil {
		where = append(where, fmt.Sprintf("created_at <= $%d", n))
		args = append(args, *q.Until)
		n++
	}
	if q.Cursor != nil {
		where = append(where, fmt.Sprintf("created_at < $%d", n))
		args = append(args, *q.Cursor)
		n++
	}

	limit := q.Limit
	if limit <= 0 {
		limit = 50
	}

	query := "SELECT id, user_id, service_token_id, action, resource_type, resource_id, metadata, host(ip_address), created_at FROM audit_log WHERE "
	for i, w := range where {
		if i > 0 {
			query += " AND "
		}
		query += w
	}
	query += fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d", n)
	args = append(args, limit)

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("querying audit log: %w", err)
	}
	defer rows.Close()

	var entries []model.AuditEntry
	for rows.Next() {
		var e model.AuditEntry
		if err := rows.Scan(&e.ID, &e.UserID, &e.ServiceTokenID, &e.Action, &e.ResourceType, &e.ResourceID, &e.Metadata, &e.IPAddress, &e.CreatedAt); err != nil {
			return nil, fmt.Errorf("scanning audit log entry: %w", err)
		}
		entries = append(entries, e)
	}
	return entries, rows.Err()
}
