package store

import (
	"context"
	"fmt"
	"strings"
)

func (s *Store) LookupSession(ctx context.Context, token string) (string, error) {
	// Better Auth signs cookies as "token.signature" — strip the signature
	if idx := strings.IndexByte(token, '.'); idx > 0 {
		token = token[:idx]
	}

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
