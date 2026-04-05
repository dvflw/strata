package store

import (
	"context"
	"fmt"
)

func (s *Store) LookupSession(ctx context.Context, token string) (string, error) {
	var userID string
	err := s.pool.QueryRow(ctx,
		`SELECT "userId" FROM session WHERE token = $1 AND "expiresAt" > now()`,
		token,
	).Scan(&userID)
	if err != nil {
		return "", fmt.Errorf("looking up session: %w", err)
	}
	return userID, nil
}
