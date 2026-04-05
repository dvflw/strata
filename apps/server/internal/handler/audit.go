package handler

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/mikekenway/strata/apps/server/internal/model"
	"github.com/mikekenway/strata/apps/server/internal/store"
)

type AuditStore interface {
	QueryAuditLog(ctx context.Context, q store.AuditQuery) ([]model.AuditEntry, error)
}

type Audit struct {
	store AuditStore
}

func NewAudit(store AuditStore) *Audit {
	return &Audit{store: store}
}

func (h *Audit) Get(w http.ResponseWriter, r *http.Request) {
	q := store.AuditQuery{}

	if v := r.URL.Query().Get("user_id"); v != "" {
		q.UserID = &v
	}
	if v := r.URL.Query().Get("action"); v != "" {
		q.Action = &v
	}
	if v := r.URL.Query().Get("resource_type"); v != "" {
		q.ResourceType = &v
	}
	if v := r.URL.Query().Get("resource_id"); v != "" {
		q.ResourceID = &v
	}
	if v := r.URL.Query().Get("since"); v != "" {
		t, err := time.Parse(time.RFC3339, v)
		if err != nil {
			respondError(w, http.StatusBadRequest, "invalid since format, use RFC3339")
			return
		}
		q.Since = &t
	}
	if v := r.URL.Query().Get("until"); v != "" {
		t, err := time.Parse(time.RFC3339, v)
		if err != nil {
			respondError(w, http.StatusBadRequest, "invalid until format, use RFC3339")
			return
		}
		q.Until = &t
	}
	if v := r.URL.Query().Get("cursor"); v != "" {
		t, err := time.Parse(time.RFC3339, v)
		if err != nil {
			respondError(w, http.StatusBadRequest, "invalid cursor format, use RFC3339")
			return
		}
		q.Cursor = &t
	}
	if v := r.URL.Query().Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			respondError(w, http.StatusBadRequest, "invalid limit value")
			return
		}
		q.Limit = n
	}

	entries, err := h.store.QueryAuditLog(r.Context(), q)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if entries == nil {
		entries = []model.AuditEntry{}
	}
	respondJSON(w, http.StatusOK, entries)
}
