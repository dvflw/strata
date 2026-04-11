package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/mikekenway/strata/apps/server/internal/middleware"
	"github.com/mikekenway/strata/apps/server/internal/store"
)

const (
	deviceCodeTTL     = 15 * time.Minute
	cliSessionTTL     = 30 * 24 * time.Hour
	devicePollSeconds = 2
)

type DeviceAuthStore interface {
	CreateDeviceCode(ctx context.Context, ttl time.Duration) (*store.DeviceCode, error)
	ApproveDeviceCode(ctx context.Context, userCode, userID string, sessionTTL time.Duration) error
	ConsumeDeviceAccessToken(ctx context.Context, deviceCode string) (string, error)
}

type DeviceAuth struct {
	store  DeviceAuthStore
	webURL string
}

func NewDeviceAuth(s DeviceAuthStore, webURL string) *DeviceAuth {
	return &DeviceAuth{store: s, webURL: strings.TrimRight(webURL, "/")}
}

func (h *DeviceAuth) PublicRoutes() chi.Router {
	r := chi.NewRouter()
	r.Post("/code", h.requestCode)
	r.Post("/token", h.pollToken)
	return r
}

func (h *DeviceAuth) ApproveRoute(w http.ResponseWriter, r *http.Request) {
	h.approve(w, r)
}

func (h *DeviceAuth) requestCode(w http.ResponseWriter, r *http.Request) {
	code, err := h.store.CreateDeviceCode(r.Context(), deviceCodeTTL)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	verificationURI := h.webURL + "/cli"
	verificationURIComplete := verificationURI + "?code=" + code.UserCode

	writeRawJSON(w, http.StatusOK, map[string]any{
		"device_code":               code.DeviceCode,
		"user_code":                 code.UserCode,
		"verification_uri":          verificationURI,
		"verification_uri_complete": verificationURIComplete,
		"expires_in":                int(time.Until(code.ExpiresAt).Seconds()),
		"interval":                  devicePollSeconds,
	})
}

func (h *DeviceAuth) pollToken(w http.ResponseWriter, r *http.Request) {
	var body struct {
		DeviceCode string `json:"device_code"`
	}
	if err := decodeJSON(r, &body); err != nil || body.DeviceCode == "" {
		respondError(w, http.StatusBadRequest, "device_code is required")
		return
	}

	token, err := h.store.ConsumeDeviceAccessToken(r.Context(), body.DeviceCode)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrAuthorizationPending):
			writeRawJSON(w, http.StatusOK, map[string]string{"error": "authorization_pending"})
		case errors.Is(err, store.ErrDeviceCodeExpired):
			writeRawJSON(w, http.StatusOK, map[string]string{"error": "expired_token"})
		case errors.Is(err, store.ErrDeviceCodeNotFound):
			writeRawJSON(w, http.StatusOK, map[string]string{"error": "access_denied"})
		default:
			respondError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	writeRawJSON(w, http.StatusOK, map[string]string{"access_token": token})
}

// writeRawJSON writes a JSON response body without the {data: ...} envelope.
// Used for the device-code flow which follows RFC 8628 response shapes.
func writeRawJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data) //nolint:errcheck
}

func (h *DeviceAuth) approve(w http.ResponseWriter, r *http.Request) {
	identity := middleware.GetIdentity(r.Context())
	if identity == nil || identity.UserID == nil || *identity.UserID == "" {
		respondError(w, http.StatusUnauthorized, "must be logged in via the web app")
		return
	}

	var body struct {
		UserCode string `json:"user_code"`
	}
	if err := decodeJSON(r, &body); err != nil || body.UserCode == "" {
		respondError(w, http.StatusBadRequest, "user_code is required")
		return
	}

	if err := h.store.ApproveDeviceCode(r.Context(), body.UserCode, *identity.UserID, cliSessionTTL); err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
