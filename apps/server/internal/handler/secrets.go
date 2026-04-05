package handler

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/mikekenway/strata/apps/server/internal/model"
)

type SecretsService interface {
	SetSecret(ctx context.Context, envID, key, value string) error
	GetSecret(ctx context.Context, envID, key string) (*model.Secret, error)
	ListSecrets(ctx context.Context, envID string) ([]model.Secret, error)
	DeleteSecret(ctx context.Context, envID, key string) error
}

type Secrets struct {
	svc SecretsService
}

func NewSecrets(svc SecretsService) *Secrets {
	return &Secrets{svc: svc}
}

func (h *Secrets) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/", h.list)
	r.Post("/", h.set)
	r.Get("/{key}", h.get)
	r.Put("/{key}", h.update)
	r.Delete("/{key}", h.delete)
	return r
}

func (h *Secrets) list(w http.ResponseWriter, r *http.Request) {
	envID := chi.URLParam(r, "envId")
	secrets, err := h.svc.ListSecrets(r.Context(), envID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if secrets == nil {
		secrets = []model.Secret{}
	}
	respondJSON(w, http.StatusOK, secrets)
}

func (h *Secrets) set(w http.ResponseWriter, r *http.Request) {
	envID := chi.URLParam(r, "envId")
	var body struct {
		Key   string `json:"key"`
		Value string `json:"value"`
	}
	if err := decodeJSON(r, &body); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if body.Key == "" {
		respondError(w, http.StatusBadRequest, "key is required")
		return
	}
	if err := h.svc.SetSecret(r.Context(), envID, body.Key, body.Value); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	secret, err := h.svc.GetSecret(r.Context(), envID, body.Key)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusCreated, secret)
}

func (h *Secrets) get(w http.ResponseWriter, r *http.Request) {
	envID := chi.URLParam(r, "envId")
	key := chi.URLParam(r, "key")
	secret, err := h.svc.GetSecret(r.Context(), envID, key)
	if err != nil {
		respondError(w, http.StatusNotFound, "secret not found")
		return
	}
	respondJSON(w, http.StatusOK, secret)
}

func (h *Secrets) update(w http.ResponseWriter, r *http.Request) {
	envID := chi.URLParam(r, "envId")
	key := chi.URLParam(r, "key")
	var body struct {
		Value string `json:"value"`
	}
	if err := decodeJSON(r, &body); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := h.svc.SetSecret(r.Context(), envID, key, body.Value); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	secret, err := h.svc.GetSecret(r.Context(), envID, key)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, secret)
}

func (h *Secrets) delete(w http.ResponseWriter, r *http.Request) {
	envID := chi.URLParam(r, "envId")
	key := chi.URLParam(r, "key")
	if err := h.svc.DeleteSecret(r.Context(), envID, key); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
