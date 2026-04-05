package handler

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/mikekenway/strata/apps/server/internal/model"
)

type OIDCPolicyStore interface {
	ListOIDCPolicies(ctx context.Context, envID string) ([]model.OIDCPolicy, error)
	CreateOIDCPolicy(ctx context.Context, envID, issuer, subjectPattern string) (model.OIDCPolicy, error)
	DeleteOIDCPolicy(ctx context.Context, id string) error
}

type OIDCPolicies struct {
	store OIDCPolicyStore
}

func NewOIDCPolicies(store OIDCPolicyStore) *OIDCPolicies {
	return &OIDCPolicies{store: store}
}

func (h *OIDCPolicies) EnvRoutes() chi.Router {
	r := chi.NewRouter()
	r.Get("/", h.list)
	r.Post("/", h.create)
	return r
}

func (h *OIDCPolicies) Routes() chi.Router {
	r := chi.NewRouter()
	r.Delete("/", h.delete)
	return r
}

func (h *OIDCPolicies) list(w http.ResponseWriter, r *http.Request) {
	envID := chi.URLParam(r, "envId")
	policies, err := h.store.ListOIDCPolicies(r.Context(), envID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if policies == nil {
		policies = []model.OIDCPolicy{}
	}
	respondJSON(w, http.StatusOK, policies)
}

func (h *OIDCPolicies) create(w http.ResponseWriter, r *http.Request) {
	envID := chi.URLParam(r, "envId")
	var body struct {
		Issuer         string `json:"issuer"`
		SubjectPattern string `json:"subject_pattern"`
	}
	if err := decodeJSON(r, &body); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if body.Issuer == "" || body.SubjectPattern == "" {
		respondError(w, http.StatusBadRequest, "issuer and subject_pattern are required")
		return
	}
	policy, err := h.store.CreateOIDCPolicy(r.Context(), envID, body.Issuer, body.SubjectPattern)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusCreated, policy)
}

func (h *OIDCPolicies) delete(w http.ResponseWriter, r *http.Request) {
	policyID := chi.URLParam(r, "policyId")
	if err := h.store.DeleteOIDCPolicy(r.Context(), policyID); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
