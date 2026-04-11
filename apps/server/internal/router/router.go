package router

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/mikekenway/strata/apps/server/internal/handler"
	"github.com/mikekenway/strata/apps/server/internal/middleware"
	"github.com/mikekenway/strata/apps/server/internal/service"
	"github.com/mikekenway/strata/apps/server/internal/store"
)

func New(s *store.Store, secretsSvc *service.Secrets, auth *middleware.Auth, audit *middleware.AuditLogger, webURL string) chi.Router {
	r := chi.NewRouter()

	r.Use(chimiddleware.RequestID)
	r.Use(chimiddleware.Logger)
	r.Use(chimiddleware.Recoverer)

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok")) //nolint:errcheck
	})

	projects := handler.NewProjects(s)
	envs := handler.NewEnvironments(s)
	secrets := handler.NewSecrets(secretsSvc)
	tokens := handler.NewServiceTokens(s)
	members := handler.NewMembers(s)
	auditH := handler.NewAudit(s)
	oidc := handler.NewOIDCPolicies(s)
	deviceAuth := handler.NewDeviceAuth(s, webURL)

	// Unauthenticated device-code endpoints (the CLI calls these before it
	// has a session token).
	r.Mount("/auth/device", deviceAuth.PublicRoutes())

	r.Group(func(r chi.Router) {
		r.Use(auth.Authenticate)
		r.Use(audit.LogMutations)

		r.Get("/users/me", func(w http.ResponseWriter, r *http.Request) {
			identity := middleware.GetIdentity(r.Context())
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(map[string]any{"data": identity}) //nolint:errcheck
		})

		r.Post("/auth/device/approve", deviceAuth.ApproveRoute)

		r.Mount("/projects", projects.CollectionRoutes())

		r.Route("/projects/{id}", func(r chi.Router) {
			r.Mount("/", projects.Routes())
			r.Mount("/members", members.Routes())
			r.Mount("/environments", envs.ProjectRoutes())
			r.Get("/audit-log", auditH.Get)
		})

		r.Route("/environments/{envId}", func(r chi.Router) {
			r.Mount("/", envs.Routes())
			r.Mount("/secrets", secrets.Routes())
			r.Mount("/tokens", tokens.Routes())
			r.Mount("/oidc-policies", oidc.EnvRoutes())
		})

		r.Mount("/tokens/{tokenId}", tokens.RevokeRoutes())
		r.Mount("/oidc-policies/{policyId}", oidc.Routes())
	})

	return r
}
