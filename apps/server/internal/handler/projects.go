package handler

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/mikekenway/strata/apps/server/internal/model"
)

type ProjectStore interface {
	ListProjects(ctx context.Context, orgID string) ([]model.Project, error)
	CreateProject(ctx context.Context, orgID, name string) (model.Project, error)
	GetProject(ctx context.Context, id string) (model.Project, error)
	UpdateProject(ctx context.Context, id, name string) (model.Project, error)
	DeleteProject(ctx context.Context, id string) error
}

type Projects struct {
	store ProjectStore
}

func NewProjects(store ProjectStore) *Projects {
	return &Projects{store: store}
}

func (h *Projects) OrgRoutes() chi.Router {
	r := chi.NewRouter()
	r.Get("/", h.list)
	r.Post("/", h.create)
	return r
}

func (h *Projects) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/", h.get)
	r.Put("/", h.update)
	r.Delete("/", h.delete)
	return r
}

func (h *Projects) list(w http.ResponseWriter, r *http.Request) {
	orgID := chi.URLParam(r, "orgId")
	projects, err := h.store.ListProjects(r.Context(), orgID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if projects == nil {
		projects = []model.Project{}
	}
	respondJSON(w, http.StatusOK, projects)
}

func (h *Projects) create(w http.ResponseWriter, r *http.Request) {
	orgID := chi.URLParam(r, "orgId")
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
	project, err := h.store.CreateProject(r.Context(), orgID, body.Name)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusCreated, project)
}

func (h *Projects) get(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	project, err := h.store.GetProject(r.Context(), id)
	if err != nil {
		respondError(w, http.StatusNotFound, "project not found")
		return
	}
	respondJSON(w, http.StatusOK, project)
}

func (h *Projects) update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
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
	project, err := h.store.UpdateProject(r.Context(), id, body.Name)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, project)
}

func (h *Projects) delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.store.DeleteProject(r.Context(), id); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
