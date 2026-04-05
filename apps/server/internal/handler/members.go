package handler

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/mikekenway/strata/apps/server/internal/model"
)

type MemberStore interface {
	ListMembers(ctx context.Context, projectID string) ([]model.Membership, error)
	AddMember(ctx context.Context, userID, projectID, roleID string) (model.Membership, error)
	GetMembership(ctx context.Context, userID, projectID string) (model.Membership, error)
	UpdateMemberRole(ctx context.Context, userID, projectID, roleID string) (model.Membership, error)
	RemoveMember(ctx context.Context, userID, projectID string) error
	GetEnvironmentAccess(ctx context.Context, membershipID string) ([]model.EnvironmentAccess, error)
	SetEnvironmentAccess(ctx context.Context, membershipID, environmentID string, canWrite bool) (model.EnvironmentAccess, error)
}

type Members struct {
	store MemberStore
}

func NewMembers(store MemberStore) *Members {
	return &Members{store: store}
}

func (h *Members) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/", h.list)
	r.Post("/", h.add)
	r.Put("/{userId}", h.updateRole)
	r.Delete("/{userId}", h.remove)
	r.Get("/{userId}/access", h.getAccess)
	r.Put("/{userId}/access", h.setAccess)
	return r
}

func (h *Members) list(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "id")
	members, err := h.store.ListMembers(r.Context(), projectID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if members == nil {
		members = []model.Membership{}
	}
	respondJSON(w, http.StatusOK, members)
}

func (h *Members) add(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "id")
	var body struct {
		UserID string `json:"user_id"`
		RoleID string `json:"role_id"`
	}
	if err := decodeJSON(r, &body); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if body.UserID == "" || body.RoleID == "" {
		respondError(w, http.StatusBadRequest, "user_id and role_id are required")
		return
	}
	member, err := h.store.AddMember(r.Context(), body.UserID, projectID, body.RoleID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusCreated, member)
}

func (h *Members) updateRole(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "id")
	userID := chi.URLParam(r, "userId")
	var body struct {
		RoleID string `json:"role_id"`
	}
	if err := decodeJSON(r, &body); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if body.RoleID == "" {
		respondError(w, http.StatusBadRequest, "role_id is required")
		return
	}
	member, err := h.store.UpdateMemberRole(r.Context(), userID, projectID, body.RoleID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, member)
}

func (h *Members) remove(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "id")
	userID := chi.URLParam(r, "userId")
	if err := h.store.RemoveMember(r.Context(), userID, projectID); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Members) getAccess(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "id")
	userID := chi.URLParam(r, "userId")
	membership, err := h.store.GetMembership(r.Context(), userID, projectID)
	if err != nil {
		respondError(w, http.StatusNotFound, "membership not found")
		return
	}
	access, err := h.store.GetEnvironmentAccess(r.Context(), membership.ID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if access == nil {
		access = []model.EnvironmentAccess{}
	}
	respondJSON(w, http.StatusOK, access)
}

func (h *Members) setAccess(w http.ResponseWriter, r *http.Request) {
	projectID := chi.URLParam(r, "id")
	userID := chi.URLParam(r, "userId")
	var body struct {
		Access []struct {
			EnvironmentID string `json:"environment_id"`
			CanWrite      bool   `json:"can_write"`
		} `json:"access"`
	}
	if err := decodeJSON(r, &body); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	membership, err := h.store.GetMembership(r.Context(), userID, projectID)
	if err != nil {
		respondError(w, http.StatusNotFound, "membership not found")
		return
	}
	results := make([]model.EnvironmentAccess, 0, len(body.Access))
	for _, a := range body.Access {
		ea, err := h.store.SetEnvironmentAccess(r.Context(), membership.ID, a.EnvironmentID, a.CanWrite)
		if err != nil {
			respondError(w, http.StatusInternalServerError, err.Error())
			return
		}
		results = append(results, ea)
	}
	respondJSON(w, http.StatusOK, results)
}
