package store_test

import (
	"context"
	"testing"
)

func TestCreateProject(t *testing.T) {
	db := setupTestDB(t)
	defer db.Cleanup()

	ctx := context.Background()

	proj, err := db.Store.CreateProject(ctx, "My Project")
	if err != nil {
		t.Fatalf("CreateProject failed: %v", err)
	}
	if proj.ID == "" {
		t.Error("expected non-empty ID")
	}
	if proj.Name != "My Project" {
		t.Errorf("expected name 'My Project', got %q", proj.Name)
	}
}

func TestGetProject(t *testing.T) {
	db := setupTestDB(t)
	defer db.Cleanup()

	ctx := context.Background()

	created, err := db.Store.CreateProject(ctx, "GetProj Test")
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

	for _, name := range []string{"Project 1", "Project 2"} {
		if _, err := db.Store.CreateProject(ctx, name); err != nil {
			t.Fatalf("CreateProject failed: %v", err)
		}
	}

	projects, err := db.Store.ListProjects(ctx)
	if err != nil {
		t.Fatalf("ListProjects failed: %v", err)
	}
	if len(projects) < 2 {
		t.Errorf("expected at least 2 projects, got %d", len(projects))
	}
}

func TestUpdateProject(t *testing.T) {
	db := setupTestDB(t)
	defer db.Cleanup()

	ctx := context.Background()

	proj, err := db.Store.CreateProject(ctx, "Old Name")
	if err != nil {
		t.Fatalf("CreateProject failed: %v", err)
	}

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

	proj, err := db.Store.CreateProject(ctx, "To Delete")
	if err != nil {
		t.Fatalf("CreateProject failed: %v", err)
	}

	if err := db.Store.DeleteProject(ctx, proj.ID); err != nil {
		t.Fatalf("DeleteProject failed: %v", err)
	}

	_, err = db.Store.GetProject(ctx, proj.ID)
	if err == nil {
		t.Error("expected error after deletion, got nil")
	}
}
