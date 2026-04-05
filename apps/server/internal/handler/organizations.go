package handler

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/mikekenway/strata/apps/server/internal/model"
)

type OrgStore interface {
	ListOrganizations(ctx context.Context) ([]model.Organization, error)
	CreateOrganization(ctx context.Context, name string) (model.Organization, error)
}

type Organizations struct {
	store OrgStore
}

func NewOrganizations(store OrgStore) *Organizations {
	return &Organizations{store: store}
}

func (h *Organizations) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/", h.list)
	r.Post("/", h.create)
	return r
}

func (h *Organizations) list(w http.ResponseWriter, r *http.Request) {
	orgs, err := h.store.ListOrganizations(r.Context())
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if orgs == nil {
		orgs = []model.Organization{}
	}
	respondJSON(w, http.StatusOK, orgs)
}

func (h *Organizations) create(w http.ResponseWriter, r *http.Request) {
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
	org, err := h.store.CreateOrganization(r.Context(), body.Name)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusCreated, org)
}
