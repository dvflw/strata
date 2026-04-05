package store_test

import (
	"context"
	"testing"
)

func TestCreateProject(t *testing.T) {
	db := setupTestDB(t)
	defer db.Cleanup()

	ctx := context.Background()

	org, err := db.Store.CreateOrganization(ctx, "Proj Org")
	if err != nil {
		t.Fatalf("CreateOrganization failed: %v", err)
	}

	proj, err := db.Store.CreateProject(ctx, org.ID, "My Project")
	if err != nil {
		t.Fatalf("CreateProject failed: %v", err)
	}
	if proj.ID == "" {
		t.Error("expected non-empty ID")
	}
	if proj.OrgID != org.ID {
		t.Errorf("expected org_id %q, got %q", org.ID, proj.OrgID)
	}
	if proj.Name != "My Project" {
		t.Errorf("expected name 'My Project', got %q", proj.Name)
	}
}

func TestGetProject(t *testing.T) {
	db := setupTestDB(t)
	defer db.Cleanup()

	ctx := context.Background()

	org, _ := db.Store.CreateOrganization(ctx, "GetProj Org")
	created, err := db.Store.CreateProject(ctx, org.ID, "GetProj Test")
	if err != nil {
		t.Fatalf("CreateProject failed: %v", err)
	}

	got, err := db.Store.GetProject(ctx, created.ID)
	if err != nil {
		t.Fatalf("GetProject failed: %v", err)
	}
	if got.ID != created.ID {
		t.Errorf("expected ID %q, got %q", created.ID, got.ID)
	}
}

func TestListProjects(t *testing.T) {
	db := setupTestDB(t)
	defer db.Cleanup()

	ctx := context.Background()

	org, _ := db.Store.CreateOrganization(ctx, "ListProj Org")
	for _, name := range []string{"Project 1", "Project 2"} {
		if _, err := db.Store.CreateProject(ctx, org.ID, name); err != nil {
			t.Fatalf("CreateProject failed: %v", err)
		}
	}

	projects, err := db.Store.ListProjects(ctx, org.ID)
	if err != nil {
		t.Fatalf("ListProjects failed: %v", err)
	}
	if len(projects) != 2 {
		t.Errorf("expected 2 projects, got %d", len(projects))
	}
}

func TestUpdateProject(t *testing.T) {
	db := setupTestDB(t)
	defer db.Cleanup()

	ctx := context.Background()

	org, _ := db.Store.CreateOrganization(ctx, "UpdProj Org")
	proj, _ := db.Store.CreateProject(ctx, org.ID, "Old Name")

	updated, err := db.Store.UpdateProject(ctx, proj.ID, "New Name")
	if err != nil {
		t.Fatalf("UpdateProject failed: %v", err)
	}
	if updated.Name != "New Name" {
		t.Errorf("expected name 'New Name', got %q", updated.Name)
	}
}

func TestDeleteProject(t *testing.T) {
	db := setupTestDB(t)
	defer db.Cleanup()

	ctx := context.Background()

	org, _ := db.Store.CreateOrganization(ctx, "DelProj Org")
	proj, _ := db.Store.CreateProject(ctx, org.ID, "To Delete")

	if err := db.Store.DeleteProject(ctx, proj.ID); err != nil {
		t.Fatalf("DeleteProject failed: %v", err)
	}

	_, err := db.Store.GetProject(ctx, proj.ID)
	if err == nil {
		t.Error("expected error after deletion, got nil")
	}
}
