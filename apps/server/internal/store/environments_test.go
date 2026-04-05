package store_test

import (
	"context"
	"strings"
	"testing"
)

func TestCreateEnvironment(t *testing.T) {
	db := setupTestDB(t)
	defer db.Cleanup()

	ctx := context.Background()

	org, _ := db.Store.CreateOrganization(ctx, "Env Org")
	proj, _ := db.Store.CreateProject(ctx, org.ID, "Env Project")

	env, err := db.Store.CreateEnvironment(ctx, proj.ID, "production")
	if err != nil {
		t.Fatalf("CreateEnvironment failed: %v", err)
	}
	if env.ID == "" {
		t.Error("expected non-empty ID")
	}
	if env.ProjectID != proj.ID {
		t.Errorf("expected project_id %q, got %q", proj.ID, env.ProjectID)
	}
	if env.Name != "production" {
		t.Errorf("expected name 'production', got %q", env.Name)
	}
}

func TestListEnvironments(t *testing.T) {
	db := setupTestDB(t)
	defer db.Cleanup()

	ctx := context.Background()

	org, _ := db.Store.CreateOrganization(ctx, "ListEnv Org")
	proj, _ := db.Store.CreateProject(ctx, org.ID, "ListEnv Project")

	for _, name := range []string{"staging", "production"} {
		if _, err := db.Store.CreateEnvironment(ctx, proj.ID, name); err != nil {
			t.Fatalf("CreateEnvironment failed: %v", err)
		}
	}

	envs, err := db.Store.ListEnvironments(ctx, proj.ID)
	if err != nil {
		t.Fatalf("ListEnvironments failed: %v", err)
	}
	if len(envs) != 2 {
		t.Errorf("expected 2 environments, got %d", len(envs))
	}
}

func TestCreateEnvironmentDuplicateName(t *testing.T) {
	db := setupTestDB(t)
	defer db.Cleanup()

	ctx := context.Background()

	org, _ := db.Store.CreateOrganization(ctx, "DupEnv Org")
	proj, _ := db.Store.CreateProject(ctx, org.ID, "DupEnv Project")
	db.Store.CreateEnvironment(ctx, proj.ID, "staging") //nolint:errcheck

	_, err := db.Store.CreateEnvironment(ctx, proj.ID, "staging")
	if err == nil {
		t.Error("expected error for duplicate environment name")
	}
	if !strings.Contains(err.Error(), "creating environment") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestDeleteEnvironment(t *testing.T) {
	db := setupTestDB(t)
	defer db.Cleanup()

	ctx := context.Background()

	org, _ := db.Store.CreateOrganization(ctx, "DelEnv Org")
	proj, _ := db.Store.CreateProject(ctx, org.ID, "DelEnv Project")
	env, _ := db.Store.CreateEnvironment(ctx, proj.ID, "to-delete")

	if err := db.Store.DeleteEnvironment(ctx, env.ID); err != nil {
		t.Fatalf("DeleteEnvironment failed: %v", err)
	}

	_, err := db.Store.GetEnvironment(ctx, env.ID)
	if err == nil {
		t.Error("expected error after deletion, got nil")
	}
}

func TestUpdateEnvironment(t *testing.T) {
	db := setupTestDB(t)
	defer db.Cleanup()

	ctx := context.Background()

	org, _ := db.Store.CreateOrganization(ctx, "UpdEnv Org")
	proj, _ := db.Store.CreateProject(ctx, org.ID, "UpdEnv Project")
	env, _ := db.Store.CreateEnvironment(ctx, proj.ID, "old-name")

	updated, err := db.Store.UpdateEnvironment(ctx, env.ID, "new-name")
	if err != nil {
		t.Fatalf("UpdateEnvironment failed: %v", err)
	}
	if updated.Name != "new-name" {
		t.Errorf("expected name 'new-name', got %q", updated.Name)
	}
}
