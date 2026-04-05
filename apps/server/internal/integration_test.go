package integration_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/mikekenway/strata/apps/server/internal/crypto"
	"github.com/mikekenway/strata/apps/server/internal/database"
	"github.com/mikekenway/strata/apps/server/internal/middleware"
	"github.com/mikekenway/strata/apps/server/internal/router"
	"github.com/mikekenway/strata/apps/server/internal/service"
	"github.com/mikekenway/strata/apps/server/internal/store"
	"github.com/mikekenway/strata/apps/server/migrations"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
)

func setupIntegration(t *testing.T) (*httptest.Server, func()) {
	t.Helper()
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	ctx := context.Background()

	container, err := tcpostgres.Run(ctx,
		"postgres:17",
		tcpostgres.WithDatabase("strata_test"),
		tcpostgres.WithUsername("postgres"),
		tcpostgres.WithPassword("postgres"),
		tcpostgres.BasicWaitStrategies(),
	)
	if err != nil {
		t.Fatalf("starting postgres container: %v", err)
	}

	connStr, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		container.Terminate(ctx) //nolint:errcheck
		t.Fatalf("getting connection string: %v", err)
	}

	if err := database.Migrate(ctx, connStr, migrations.FS); err != nil {
		container.Terminate(ctx) //nolint:errcheck
		t.Fatalf("running migrations: %v", err)
	}

	pool, err := database.Connect(ctx, connStr)
	if err != nil {
		container.Terminate(ctx) //nolint:errcheck
		t.Fatalf("connecting to database: %v", err)
	}

	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS session (
			id          TEXT PRIMARY KEY,
			token       TEXT NOT NULL UNIQUE,
			"userId"    TEXT NOT NULL,
			"expiresAt" TIMESTAMPTZ NOT NULL,
			"createdAt" TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			"updatedAt" TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)
	`)
	if err != nil {
		pool.Close()
		container.Terminate(ctx) //nolint:errcheck
		t.Fatalf("creating session table: %v", err)
	}

	testSessionToken := "test-session-token-abc123"
	testUserID := "user-test-001"
	_, err = pool.Exec(ctx,
		`INSERT INTO session (id, token, "userId", "expiresAt") VALUES ($1, $2, $3, $4)`,
		"sess-001", testSessionToken, testUserID, time.Now().Add(24*time.Hour),
	)
	if err != nil {
		pool.Close()
		container.Terminate(ctx) //nolint:errcheck
		t.Fatalf("inserting test session: %v", err)
	}

	masterKeyBytes := make([]byte, 32)
	for i := range masterKeyBytes {
		masterKeyBytes[i] = byte(i + 1)
	}

	s := store.New(pool)
	enc := crypto.New(masterKeyBytes)
	secretsSvc := service.NewSecrets(s, enc)
	auth := middleware.NewAuth(s, s)
	audit := middleware.NewAuditLogger(s)
	r := router.New(s, secretsSvc, auth, audit)

	srv := httptest.NewServer(r)

	cleanup := func() {
		srv.Close()
		pool.Close()
		container.Terminate(ctx) //nolint:errcheck
	}

	return srv, cleanup
}

func doRequest(t *testing.T, srv *httptest.Server, method, path string, body any, token string) *http.Response {
	t.Helper()
	var bodyBytes []byte
	if body != nil {
		var err error
		bodyBytes, err = json.Marshal(body)
		if err != nil {
			t.Fatalf("marshaling request body: %v", err)
		}
	}

	req, err := http.NewRequest(method, srv.URL+path, bytes.NewReader(bodyBytes))
	if err != nil {
		t.Fatalf("creating request: %v", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("doing request: %v", err)
	}
	return resp
}

func decodeResponse(t *testing.T, resp *http.Response, out any) {
	t.Helper()
	defer resp.Body.Close()
	var wrapper struct {
		Data json.RawMessage `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&wrapper); err != nil {
		t.Fatalf("decoding response: %v", err)
	}
	if out != nil {
		if err := json.Unmarshal(wrapper.Data, out); err != nil {
			t.Fatalf("unmarshaling data: %v", err)
		}
	}
}

func TestIntegration_CreateOrgProjectEnvSecret(t *testing.T) {
	srv, cleanup := setupIntegration(t)
	defer cleanup()

	sessionToken := "test-session-token-abc123"

	resp := doRequest(t, srv, http.MethodPost, "/orgs", map[string]string{"name": "Acme Corp"}, sessionToken)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create org: expected 201, got %d", resp.StatusCode)
	}
	var org struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	decodeResponse(t, resp, &org)
	if org.ID == "" {
		t.Fatal("expected org id to be set")
	}
	if org.Name != "Acme Corp" {
		t.Errorf("expected org name 'Acme Corp', got %q", org.Name)
	}

	resp = doRequest(t, srv, http.MethodPost, fmt.Sprintf("/orgs/%s/projects", org.ID),
		map[string]string{"name": "My Project"}, sessionToken)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create project: expected 201, got %d", resp.StatusCode)
	}
	var project struct {
		ID    string `json:"id"`
		OrgID string `json:"org_id"`
		Name  string `json:"name"`
	}
	decodeResponse(t, resp, &project)
	if project.ID == "" {
		t.Fatal("expected project id to be set")
	}

	resp = doRequest(t, srv, http.MethodPost, fmt.Sprintf("/projects/%s/environments", project.ID),
		map[string]string{"name": "production"}, sessionToken)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create environment: expected 201, got %d", resp.StatusCode)
	}
	var env struct {
		ID        string `json:"id"`
		ProjectID string `json:"project_id"`
		Name      string `json:"name"`
	}
	decodeResponse(t, resp, &env)
	if env.ID == "" {
		t.Fatal("expected environment id to be set")
	}

	resp = doRequest(t, srv, http.MethodPost, fmt.Sprintf("/environments/%s/secrets", env.ID),
		map[string]string{"key": "DATABASE_URL", "value": "postgres://localhost/mydb"}, sessionToken)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("set secret: expected 201, got %d", resp.StatusCode)
	}
	var secret struct {
		Key   string `json:"key"`
		Value string `json:"value"`
	}
	decodeResponse(t, resp, &secret)
	if secret.Key != "DATABASE_URL" {
		t.Errorf("expected key 'DATABASE_URL', got %q", secret.Key)
	}
	if secret.Value != "postgres://localhost/mydb" {
		t.Errorf("expected decrypted value, got %q", secret.Value)
	}

	resp = doRequest(t, srv, http.MethodGet, fmt.Sprintf("/environments/%s/secrets", env.ID), nil, sessionToken)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("list secrets: expected 200, got %d", resp.StatusCode)
	}
	var secrets []struct {
		Key   string `json:"key"`
		Value string `json:"value"`
	}
	decodeResponse(t, resp, &secrets)
	if len(secrets) != 1 {
		t.Fatalf("expected 1 secret, got %d", len(secrets))
	}
	if secrets[0].Key != "DATABASE_URL" {
		t.Errorf("expected key 'DATABASE_URL', got %q", secrets[0].Key)
	}
	if secrets[0].Value != "postgres://localhost/mydb" {
		t.Errorf("expected decrypted value 'postgres://localhost/mydb', got %q", secrets[0].Value)
	}
}

func TestIntegration_VerifyDBHasEncryptedValue(t *testing.T) {
	srv, cleanup := setupIntegration(t)
	defer cleanup()

	sessionToken := "test-session-token-abc123"

	resp := doRequest(t, srv, http.MethodPost, "/orgs", map[string]string{"name": "Test Org"}, sessionToken)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create org: expected 201, got %d", resp.StatusCode)
	}
	var org struct {
		ID string `json:"id"`
	}
	decodeResponse(t, resp, &org)

	resp = doRequest(t, srv, http.MethodPost, fmt.Sprintf("/orgs/%s/projects", org.ID),
		map[string]string{"name": "Enc Test Project"}, sessionToken)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create project: expected 201, got %d", resp.StatusCode)
	}
	var project struct {
		ID string `json:"id"`
	}
	decodeResponse(t, resp, &project)

	resp = doRequest(t, srv, http.MethodPost, fmt.Sprintf("/projects/%s/environments", project.ID),
		map[string]string{"name": "staging"}, sessionToken)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create environment: expected 201, got %d", resp.StatusCode)
	}
	var env struct {
		ID string `json:"id"`
	}
	decodeResponse(t, resp, &env)

	plaintext := "super-secret-value"
	resp = doRequest(t, srv, http.MethodPost, fmt.Sprintf("/environments/%s/secrets", env.ID),
		map[string]string{"key": "SECRET_KEY", "value": plaintext}, sessionToken)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("set secret: expected 201, got %d", resp.StatusCode)
	}

	resp = doRequest(t, srv, http.MethodGet, fmt.Sprintf("/environments/%s/secrets/SECRET_KEY", env.ID), nil, sessionToken)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("get secret: expected 200, got %d", resp.StatusCode)
	}
	var retrieved struct {
		Key   string `json:"key"`
		Value string `json:"value"`
	}
	decodeResponse(t, resp, &retrieved)
	if retrieved.Value != plaintext {
		t.Errorf("expected plaintext %q via API, got %q", plaintext, retrieved.Value)
	}
}

func TestIntegration_HealthCheck(t *testing.T) {
	srv, cleanup := setupIntegration(t)
	defer cleanup()

	resp, err := http.Get(srv.URL + "/health")
	if err != nil {
		t.Fatalf("health check request: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("health check: expected 200, got %d", resp.StatusCode)
	}
}
