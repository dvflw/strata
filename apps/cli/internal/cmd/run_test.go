package cmd

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mikekenway/strata/apps/cli/internal/api"
)

func TestRunCommandInjectsSecrets(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/environments/env-1/secrets" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		secrets := []api.Secret{
			{ID: "s1", Key: "GREETING", Value: "hello"},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"data": secrets}) //nolint:errcheck
	}))
	defer srv.Close()

	client := api.NewWithServiceToken(srv.URL, "test-service-token")
	lines, err := RunCommand(context.Background(), client, "env-1", []string{"sh", "-c", "echo $GREETING"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(lines) == 0 || lines[0] != "hello" {
		t.Errorf("unexpected output: %v", lines)
	}
}

func TestRunCommandNoCommandError(t *testing.T) {
	client := api.NewWithServiceToken("http://localhost", "tok")
	_, err := RunCommand(context.Background(), client, "env-1", nil)
	if err == nil {
		t.Fatal("expected error for empty command")
	}
}
