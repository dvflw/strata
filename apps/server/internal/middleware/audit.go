package middleware

import (
	"context"
	"net"
	"net/http"
	"strings"

	"github.com/mikekenway/strata/apps/server/internal/model"
	"github.com/mikekenway/strata/apps/server/internal/store"
)

type auditLogStore interface {
	WriteAuditLog(ctx context.Context, entry store.AuditLogEntry) (model.AuditEntry, error)
}

type AuditLogger struct {
	store auditLogStore
}

func NewAuditLogger(s auditLogStore) *AuditLogger {
	return &AuditLogger{store: s}
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func (a *AuditLogger) LogMutations(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet || r.Method == http.MethodHead || r.Method == http.MethodOptions {
			next.ServeHTTP(w, r)
			return
		}

		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)

		if rec.status >= 400 {
			return
		}

		identity := GetIdentity(r.Context())
		entry := store.AuditLogEntry{
			Action:    deriveAction(r.Method, r.URL.Path),
			IPAddress: clientIP(r),
		}
		if identity != nil {
			entry.UserID = identity.UserID
			entry.ServiceTokenID = identity.ServiceTokenID
		}

		go func() {
			a.store.WriteAuditLog(context.Background(), entry) //nolint:errcheck
		}()
	})
}

func deriveAction(method, path string) string {
	return strings.ToLower(method) + ":" + path
}

func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.SplitN(xff, ",", 2)
		ip := strings.TrimSpace(parts[0])
		if ip != "" {
			return ip
		}
	}
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return strings.TrimSpace(xri)
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
