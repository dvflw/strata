package handler

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/mikekenway/strata/apps/server/internal/model"
)

type ServiceTokenStore interface {
	ListServiceTokens(ctx context.Context, envID string) ([]model.ServiceToken, error)
	CreateServiceToken(ctx context.Context, envID, tokenHash, label string, expiresAt *time.Time) (model.ServiceToken, error)
	DeleteServiceToken(ctx context.Context, id string) error
}

type ServiceTokens struct {
	store ServiceTokenStore
}

func NewServiceTokens(store ServiceTokenStore) *ServiceTokens {
	return &ServiceTokens{store: store}
}

func (h *ServiceTokens) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/", h.list)
	r.Post("/", h.create)
	return r
}

func (h *ServiceTokens) RevokeRoutes() chi.Router {
	r := chi.NewRouter()
	r.Delete("/", h.revoke)
	return r
}

func (h *ServiceTokens) list(w http.ResponseWriter, r *http.Request) {
	envID := chi.URLParam(r, "envId")
	tokens, err := h.store.ListServiceTokens(r.Context(), envID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if tokens == nil {
		tokens = []model.ServiceToken{}
	}
	respondJSON(w, http.StatusOK, tokens)
}

func (h *ServiceTokens) create(w http.ResponseWriter, r *http.Request) {
	envID := chi.URLParam(r, "envId")
	var body struct {
		Label string `json:"label"`
	}
	if err := decodeJSON(r, &body); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	rawBytes := make([]byte, 32)
	if _, err := rand.Read(rawBytes); err != nil {
		respondError(w, http.StatusInternalServerError, "failed to generate token")
		return
	}
	rawToken := hex.EncodeToString(rawBytes)

	sum := sha256.Sum256([]byte(rawToken))
	tokenHash := "sha256:" + hex.EncodeToString(sum[:])

	token, err := h.store.CreateServiceToken(r.Context(), envID, tokenHash, body.Label, nil)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusCreated, map[string]any{
		"id":             token.ID,
		"environment_id": token.EnvironmentID,
		"label":          token.Label,
		"expires_at":     token.ExpiresAt,
		"created_at":     token.CreatedAt,
		"token":          rawToken,
	})
}

func (h *ServiceTokens) revoke(w http.ResponseWriter, r *http.Request) {
	tokenID := chi.URLParam(r, "tokenId")
	if err := h.store.DeleteServiceToken(r.Context(), tokenID); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
