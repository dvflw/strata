package middleware

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/mikekenway/strata/apps/server/internal/model"
)

type contextKey string

const identityKey contextKey = "identity"

type SessionLookup interface {
	LookupSession(ctx context.Context, token string) (string, error)
}

type ServiceTokenLookup interface {
	LookupServiceToken(ctx context.Context, hash string) (model.ServiceToken, error)
}

type Auth struct {
	sessions SessionLookup
	tokens   ServiceTokenLookup
}

func NewAuth(sessions SessionLookup, tokens ServiceTokenLookup) *Auth {
	return &Auth{sessions: sessions, tokens: tokens}
}

func (a *Auth) Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		if header == "" {
			writeError(w, http.StatusUnauthorized, "missing authorization header")
			return
		}

		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 {
			writeError(w, http.StatusUnauthorized, "invalid authorization header")
			return
		}

		scheme, credential := parts[0], parts[1]

		var identity *model.Identity

		switch scheme {
		case "Bearer":
			userID, err := a.sessions.LookupSession(r.Context(), credential)
			if err != nil {
				writeError(w, http.StatusUnauthorized, "invalid or expired session")
				return
			}
			identity = &model.Identity{
				Type:   "user",
				UserID: &userID,
			}

		case "ServiceToken":
			hash := hashToken(credential)
			token, err := a.tokens.LookupServiceToken(r.Context(), hash)
			if err != nil {
				writeError(w, http.StatusUnauthorized, "invalid or expired service token")
				return
			}
			identity = &model.Identity{
				Type:           "service_token",
				ServiceTokenID: &token.ID,
				EnvironmentID:  &token.EnvironmentID,
			}

		default:
			writeError(w, http.StatusUnauthorized, "unsupported authorization scheme")
			return
		}

		ctx := context.WithValue(r.Context(), identityKey, identity)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func GetIdentity(ctx context.Context) *model.Identity {
	v, _ := ctx.Value(identityKey).(*model.Identity)
	return v
}

func hashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return "sha256:" + hex.EncodeToString(sum[:])
}

func writeError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]any{ //nolint:errcheck
		"error": map[string]string{
			"code":    http.StatusText(status),
			"message": message,
		},
	})
}
