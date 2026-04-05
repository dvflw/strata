package handler

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/mikekenway/strata/apps/server/internal/model"
)

type EnvironmentStore interface {
	ListEnvironments(ctx context.Context, projectID string) ([]model.Environment, error)
	CreateEnvironment(ctx context.Context, projectID, name string) (model.Environment, error)
	UpdateEnvironment(ctx context.Context, id, name string) (model.Environment, error)
	DeleteEnvironment(ctx context.Context, id string) error
}

type Environments struct {
	store EnvironmentStore
}

func NewEnvironments(store EnvironmentStore) *Environments {
	return &Environments{store: store}
}

func (h *Environments) ProjectRoutes() chi.Router {
	r := chi.NewRouter()
	r.Get("/", h.list)
	r.Post("/", h.create)
	return r
}

func (h *Environments) Routes() chi.Router {
	r := chi.NewRouter()
	r.Put("/", h.update)
	r.Delete("/", h.delete)
	return r
}

func (h *Environments) list(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "id")
	envs, err := h.store.ListEnvironments(r.Context(), projectID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if envs == nil {
		envs = []model.Environment{}
	}
	respondJSON(w, http.StatusOK, envs)
}

func (h *Environments) create(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "id")
	var body struct {
		Name string `json:"name"`
	}
	if err := decodeJSON(r, &body); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if body.Name == "" {
		respondError(w, http.StatusBadRequest, "name is required")
		return
	}
	env, err := h.store.CreateEnvironment(r.Context(), projectID, body.Name)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusCreated, env)
}

func (h *Environments) update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "envId")
	var body struct {
		Name string `json:"name"`
	}
	if err := decodeJSON(r, &body); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if body.Name == "" {
		respondError(w, http.StatusBadRequest, "name is required")
		return
	}
	env, err := h.store.UpdateEnvironment(r.Context(), id, body.Name)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, env)
}

func (h *Environments) delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "envId")
	if err := h.store.DeleteEnvironment(r.Context(), id); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
