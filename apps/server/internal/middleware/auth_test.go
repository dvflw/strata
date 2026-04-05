package middleware_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mikekenway/strata/apps/server/internal/middleware"
	"github.com/mikekenway/strata/apps/server/internal/model"
)

type mockSessions struct {
	sessions map[string]string
}

func (m *mockSessions) LookupSession(_ context.Context, token string) (string, error) {
	userID, ok := m.sessions[token]
	if !ok {
		return "", &lookupError{msg: "session not found"}
	}
	return userID, nil
}

type mockTokens struct {
	tokens map[string]model.ServiceToken
}

func (m *mockTokens) LookupServiceToken(_ context.Context, hash string) (model.ServiceToken, error) {
	t, ok := m.tokens[hash]
	if !ok {
		return model.ServiceToken{}, &lookupError{msg: "token not found"}
	}
	return t, nil
}

type lookupError struct {
	msg string
}

func (e *lookupError) Error() string { return e.msg }

func hashTokenForTest(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return "sha256:" + hex.EncodeToString(sum[:])
}

func newTestAuth() (*middleware.Auth, *mockSessions, *mockTokens) {
	sessions := &mockSessions{sessions: make(map[string]string)}
	tokens := &mockTokens{tokens: make(map[string]model.ServiceToken)}
	auth := middleware.NewAuth(sessions, tokens)
	return auth, sessions, tokens
}

func okHandler(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
}

func TestAuthenticate_NoHeader(t *testing.T) {
	auth, _, _ := newTestAuth()

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	auth.Authenticate(http.HandlerFunc(okHandler)).ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", rec.Code)
	}
}

func TestAuthenticate_BearerToken(t *testing.T) {
	auth, sessions, _ := newTestAuth()
	sessions.sessions["my-token"] = "user-123"

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer my-token")
	rec := httptest.NewRecorder()

	var capturedIdentity *model.Identity
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedIdentity = middleware.GetIdentity(r.Context())
		w.WriteHeader(http.StatusOK)
	})

	auth.Authenticate(handler).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}
	if capturedIdentity == nil {
		t.Fatal("expected identity in context, got nil")
	}
	if capturedIdentity.Type != "user" {
		t.Errorf("expected type 'user', got %q", capturedIdentity.Type)
	}
	if capturedIdentity.UserID == nil || *capturedIdentity.UserID != "user-123" {
		t.Errorf("expected UserID 'user-123', got %v", capturedIdentity.UserID)
	}
}

func TestAuthenticate_ServiceToken(t *testing.T) {
	auth, _, tokens := newTestAuth()

	rawToken := "raw-service-token"
	envID := "env-456"
	tokenID := "tok-789"

	tokens.tokens[hashTokenForTest(rawToken)] = model.ServiceToken{
		ID:            tokenID,
		EnvironmentID: envID,
	}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "ServiceToken "+rawToken)
	rec := httptest.NewRecorder()

	var capturedIdentity *model.Identity
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedIdentity = middleware.GetIdentity(r.Context())
		w.WriteHeader(http.StatusOK)
	})

	auth.Authenticate(handler).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}
	if capturedIdentity == nil {
		t.Fatal("expected identity in context, got nil")
	}
	if capturedIdentity.Type != "service_token" {
		t.Errorf("expected type 'service_token', got %q", capturedIdentity.Type)
	}
	if capturedIdentity.ServiceTokenID == nil || *capturedIdentity.ServiceTokenID != tokenID {
		t.Errorf("expected ServiceTokenID %q, got %v", tokenID, capturedIdentity.ServiceTokenID)
	}
	if capturedIdentity.EnvironmentID == nil || *capturedIdentity.EnvironmentID != envID {
		t.Errorf("expected EnvironmentID %q, got %v", envID, capturedIdentity.EnvironmentID)
	}
}
