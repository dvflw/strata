package store

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

var (
	ErrDeviceCodeNotFound   = errors.New("device code not found")
	ErrDeviceCodeExpired    = errors.New("device code expired")
	ErrAuthorizationPending = errors.New("authorization pending")
)

type DeviceCode struct {
	DeviceCode string
	UserCode   string
	ExpiresAt  time.Time
}

func (s *Store) CreateDeviceCode(ctx context.Context, ttl time.Duration) (*DeviceCode, error) {
	deviceCode, err := randomHex(32)
	if err != nil {
		return nil, err
	}
	userCode, err := randomUserCode()
	if err != nil {
		return nil, err
	}
	expiresAt := time.Now().Add(ttl)

	_, err = s.pool.Exec(ctx,
		`INSERT INTO device_codes (device_code, user_code, expires_at) VALUES ($1, $2, $3)`,
		deviceCode, userCode, expiresAt,
	)
	if err != nil {
		return nil, fmt.Errorf("creating device code: %w", err)
	}

	return &DeviceCode{
		DeviceCode: deviceCode,
		UserCode:   userCode,
		ExpiresAt:  expiresAt,
	}, nil
}

func (s *Store) ApproveDeviceCode(ctx context.Context, userCode, userID string, sessionTTL time.Duration) error {
	token, err := randomHex(32)
	if err != nil {
		return err
	}
	sessionExpires := time.Now().Add(sessionTTL)

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("beginning tx: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	result, err := tx.Exec(ctx,
		`UPDATE device_codes
		 SET user_id = $1, access_token = $2, approved_at = NOW()
		 WHERE user_code = $3 AND approved_at IS NULL AND expires_at > NOW()`,
		userID, token, userCode,
	)
	if err != nil {
		return fmt.Errorf("approving device code: %w", err)
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("invalid or expired code")
	}

	_, err = tx.Exec(ctx,
		`INSERT INTO cli_sessions (token, user_id, expires_at) VALUES ($1, $2, $3)`,
		token, userID, sessionExpires,
	)
	if err != nil {
		return fmt.Errorf("creating cli session: %w", err)
	}

	return tx.Commit(ctx)
}

func (s *Store) ConsumeDeviceAccessToken(ctx context.Context, deviceCode string) (string, error) {
	var expiresAt time.Time
	var approvedAt *time.Time
	var accessToken *string

	err := s.pool.QueryRow(ctx,
		`SELECT expires_at, approved_at, access_token FROM device_codes WHERE device_code = $1`,
		deviceCode,
	).Scan(&expiresAt, &approvedAt, &accessToken)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", ErrDeviceCodeNotFound
		}
		return "", fmt.Errorf("looking up device code: %w", err)
	}
	if time.Now().After(expiresAt) {
		return "", ErrDeviceCodeExpired
	}
	if approvedAt == nil || accessToken == nil {
		return "", ErrAuthorizationPending
	}
	return *accessToken, nil
}

func randomHex(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// randomUserCode returns a short human-typeable code like "ABCD-EFGH".
// Excludes visually-ambiguous characters (0/O, 1/I/L).
func randomUserCode() (string, error) {
	const alphabet = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	out := make([]byte, 0, 9)
	for i, x := range b {
		if i == 4 {
			out = append(out, '-')
		}
		out = append(out, alphabet[int(x)%len(alphabet)])
	}
	return string(out), nil
}
