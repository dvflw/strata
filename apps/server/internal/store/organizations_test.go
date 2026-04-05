package store_test

import (
	"context"
	"testing"
)

func TestCreateOrganization(t *testing.T) {
	db := setupTestDB(t)
	defer db.Cleanup()

	ctx := context.Background()

	org, err := db.Store.CreateOrganization(ctx, "Acme Corp")
	if err != nil {
		t.Fatalf("CreateOrganization failed: %v", err)
	}
	if org.ID == "" {
		t.Error("expected non-empty ID")
	}
	if org.Name != "Acme Corp" {
		t.Errorf("expected name 'Acme Corp', got %q", org.Name)
	}
}

func TestGetOrganization(t *testing.T) {
	db := setupTestDB(t)
	defer db.Cleanup()

	ctx := context.Background()

	created, err := db.Store.CreateOrganization(ctx, "Get Org Test")
	if err != nil {
		t.Fatalf("CreateOrganization failed: %v", err)
	}

	got, err := db.Store.GetOrganization(ctx, created.ID)
	if err != nil {
		t.Fatalf("GetOrganization failed: %v", err)
	}
	if got.ID != created.ID {
		t.Errorf("expected ID %q, got %q", created.ID, got.ID)
	}
	if got.Name != created.Name {
		t.Errorf("expected name %q, got %q", created.Name, got.Name)
	}
}

func TestListOrganizations(t *testing.T) {
	db := setupTestDB(t)
	defer db.Cleanup()

	ctx := context.Background()

	for _, name := range []string{"Org A", "Org B", "Org C"} {
		if _, err := db.Store.CreateOrganization(ctx, name); err != nil {
			t.Fatalf("CreateOrganization failed: %v", err)
		}
	}

	orgs, err := db.Store.ListOrganizations(ctx)
	if err != nil {
		t.Fatalf("ListOrganizations failed: %v", err)
	}
	if len(orgs) < 3 {
		t.Errorf("expected at least 3 orgs, got %d", len(orgs))
	}
}
