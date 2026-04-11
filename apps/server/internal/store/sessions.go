package store

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
)

func (s *Store) LookupSession(ctx context.Context, token string) (string, error) {
	// CLI sessions are raw random tokens (no signature suffix) and live in
	// cli_sessions. Check there first so the signature-stripping below doesn't
	// corrupt a CLI token that happens to contain a dot.
	var userID string
	err := s.pool.QueryRow(ctx,
		`SELECT user_id FROM cli_sessions WHERE token = $1 AND expires_at > NOW()`,
		token,
	).Scan(&userID)
	if err == nil {
		return userID, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return "", fmt.Errorf("looking up cli session: %w", err)
	}

	// Better Auth signs cookies as "token.signature" — strip the signature.
	if idx := strings.IndexByte(token, '.'); idx > 0 {
		token = token[:idx]
	}

	err = s.pool.QueryRow(ctx,
		`SELECT "userId" FROM session WHERE token = $1 AND "expiresAt" > NOW()`,
		token,
	).Scan(&userID)
	if err != nil {
		return "", fmt.Errorf("looking up session: %w", err)
	}
	return userID, nil
}
