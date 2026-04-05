package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func respondJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]any{"data": data}) //nolint:errcheck
}

func respondError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]any{ //nolint:errcheck
		"error": map[string]string{
			"message": message,
		},
	})
}

func TestListOrganizations(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/orgs" || r.Method != "GET" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer test-token" {
			t.Errorf("unexpected auth header: %s", r.Header.Get("Authorization"))
		}
		respondJSON(w, http.StatusOK, []Organization{{ID: "org-1", Name: "Acme"}})
	}))
	defer srv.Close()

	client := New(srv.URL, "test-token")
	orgs, err := client.ListOrganizations()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(orgs) != 1 || orgs[0].ID != "org-1" {
		t.Errorf("unexpected orgs: %v", orgs)
	}
}

func TestCreateOrganization(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]string
		json.NewDecoder(r.Body).Decode(&body) //nolint:errcheck
		if body["name"] != "Acme" {
			t.Errorf("unexpected name: %s", body["name"])
		}
		respondJSON(w, http.StatusCreated, Organization{ID: "org-1", Name: "Acme"})
	}))
	defer srv.Close()

	client := New(srv.URL, "test-token")
	org, err := client.CreateOrganization("Acme")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if org.Name != "Acme" {
		t.Errorf("unexpected org name: %s", org.Name)
	}
}

func TestListProjects(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/orgs/org-1/projects" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		respondJSON(w, http.StatusOK, []Project{{ID: "proj-1", Name: "MyApp"}})
	}))
	defer srv.Close()

	client := New(srv.URL, "test-token")
	projects, err := client.ListProjects("org-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(projects) != 1 || projects[0].ID != "proj-1" {
		t.Errorf("unexpected projects: %v", projects)
	}
}

func TestCreateProject(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		respondJSON(w, http.StatusCreated, Project{ID: "proj-1", Name: "MyApp"})
	}))
	defer srv.Close()

	client := New(srv.URL, "test-token")
	proj, err := client.CreateProject("org-1", "MyApp")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if proj.Name != "MyApp" {
		t.Errorf("unexpected project name: %s", proj.Name)
	}
}

func TestDeleteProject(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "DELETE" || r.URL.Path != "/projects/proj-1" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	client := New(srv.URL, "test-token")
	if err := client.DeleteProject("proj-1"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestListEnvironments(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/projects/proj-1/environments" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		respondJSON(w, http.StatusOK, []Environment{{ID: "env-1", Name: "production"}})
	}))
	defer srv.Close()

	client := New(srv.URL, "test-token")
	envs, err := client.ListEnvironments("proj-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(envs) != 1 || envs[0].ID != "env-1" {
		t.Errorf("unexpected envs: %v", envs)
	}
}

func TestCreateEnvironment(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		respondJSON(w, http.StatusCreated, Environment{ID: "env-1", Name: "staging"})
	}))
	defer srv.Close()

	client := New(srv.URL, "test-token")
	env, err := client.CreateEnvironment("proj-1", "staging")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if env.Name != "staging" {
		t.Errorf("unexpected env name: %s", env.Name)
	}
}

func TestListSecrets(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/environments/env-1/secrets" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		respondJSON(w, http.StatusOK, []Secret{{ID: "sec-1", Key: "DB_URL", Value: "postgres://..."}})
	}))
	defer srv.Close()

	client := New(srv.URL, "test-token")
	secrets, err := client.ListSecrets("env-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(secrets) != 1 || secrets[0].Key != "DB_URL" {
		t.Errorf("unexpected secrets: %v", secrets)
	}
}

func TestGetSecret(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/environments/env-1/secrets/DB_URL" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		respondJSON(w, http.StatusOK, Secret{ID: "sec-1", Key: "DB_URL", Value: "postgres://..."})
	}))
	defer srv.Close()

	client := New(srv.URL, "test-token")
	secret, err := client.GetSecret("env-1", "DB_URL")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if secret.Key != "DB_URL" {
		t.Errorf("unexpected key: %s", secret.Key)
	}
}

func TestSetSecret(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]string
		json.NewDecoder(r.Body).Decode(&body) //nolint:errcheck
		if body["key"] != "DB_URL" || body["value"] != "postgres://localhost" {
			t.Errorf("unexpected body: %v", body)
		}
		respondJSON(w, http.StatusCreated, Secret{ID: "sec-1", Key: "DB_URL", Value: "postgres://localhost"})
	}))
	defer srv.Close()

	client := New(srv.URL, "test-token")
	secret, err := client.SetSecret("env-1", "DB_URL", "postgres://localhost")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if secret.Value != "postgres://localhost" {
		t.Errorf("unexpected value: %s", secret.Value)
	}
}

func TestDeleteSecret(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "DELETE" || r.URL.Path != "/environments/env-1/secrets/DB_URL" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	client := New(srv.URL, "test-token")
	if err := client.DeleteSecret("env-1", "DB_URL"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestCreateServiceToken(t *testing.T) {
	expiresAt := time.Now().Add(24 * time.Hour)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]string
		json.NewDecoder(r.Body).Decode(&body) //nolint:errcheck
		if body["label"] != "deploy" {
			t.Errorf("unexpected label: %s", body["label"])
		}
		respondJSON(w, http.StatusCreated, ServiceTokenResponse{
			ServiceToken: ServiceToken{
				ID:            "tok-1",
				EnvironmentID: "env-1",
				Label:         "deploy",
				ExpiresAt:     &expiresAt,
			},
			Token: "raw-token-value",
		})
	}))
	defer srv.Close()

	client := New(srv.URL, "test-token")
	token, err := client.CreateServiceToken("env-1", "deploy")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if token.Token != "raw-token-value" {
		t.Errorf("unexpected token: %s", token.Token)
	}
	if token.Label != "deploy" {
		t.Errorf("unexpected label: %s", token.Label)
	}
}

func TestListServiceTokens(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/environments/env-1/tokens" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		respondJSON(w, http.StatusOK, []ServiceToken{{ID: "tok-1", Label: "deploy"}})
	}))
	defer srv.Close()

	client := New(srv.URL, "test-token")
	tokens, err := client.ListServiceTokens("env-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(tokens) != 1 || tokens[0].ID != "tok-1" {
		t.Errorf("unexpected tokens: %v", tokens)
	}
}

func TestRevokeServiceToken(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "DELETE" || r.URL.Path != "/tokens/tok-1" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	client := New(srv.URL, "test-token")
	if err := client.RevokeServiceToken("tok-1"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestErrorUnwrapping(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		respondError(w, http.StatusNotFound, "organization not found")
	}))
	defer srv.Close()

	client := New(srv.URL, "test-token")
	_, err := client.ListOrganizations()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if err.Error() != "organization not found" {
		t.Errorf("unexpected error message: %s", err.Error())
	}
}

func TestServiceTokenAuth(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "ServiceToken my-service-token" {
			t.Errorf("unexpected auth header: %s", r.Header.Get("Authorization"))
		}
		respondJSON(w, http.StatusOK, []Secret{})
	}))
	defer srv.Close()

	client := NewWithServiceToken(srv.URL, "my-service-token")
	_, err := client.ListSecrets("env-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
