package store_test

import (
	"context"
	"testing"
)

func setupMembershipEnv(t *testing.T, db *testDB) (orgID, projID, envID string) {
	t.Helper()
	ctx := context.Background()
	org, _ := db.Store.CreateOrganization(ctx, "Membership Org")
	proj, _ := db.Store.CreateProject(ctx, org.ID, "Membership Project")
	env, err := db.Store.CreateEnvironment(ctx, proj.ID, "staging")
	if err != nil {
		t.Fatalf("CreateEnvironment failed: %v", err)
	}
	return org.ID, proj.ID, env.ID
}

func TestAddAndListMembers(t *testing.T) {
	db := setupTestDB(t)
	defer db.Cleanup()

	ctx := context.Background()
	_, projID, _ := setupMembershipEnv(t, db)

	ownerRole, err := db.Store.GetRoleByName(ctx, "owner")
	if err != nil {
		t.Fatalf("GetRoleByName failed: %v", err)
	}

	m, err := db.Store.AddMember(ctx, "user-123", projID, ownerRole.ID)
	if err != nil {
		t.Fatalf("AddMember failed: %v", err)
	}
	if m.UserID != "user-123" {
		t.Errorf("expected user_id 'user-123', got %q", m.UserID)
	}
	if m.RoleName != "owner" {
		t.Errorf("expected role_name 'owner', got %q", m.RoleName)
	}

	members, err := db.Store.ListMembers(ctx, projID)
	if err != nil {
		t.Fatalf("ListMembers failed: %v", err)
	}
	if len(members) != 1 {
		t.Errorf("expected 1 member, got %d", len(members))
	}
}

func TestGetMembership(t *testing.T) {
	db := setupTestDB(t)
	defer db.Cleanup()

	ctx := context.Background()
	_, projID, _ := setupMembershipEnv(t, db)

	devRole, _ := db.Store.GetRoleByName(ctx, "developer")
	db.Store.AddMember(ctx, "user-get", projID, devRole.ID) //nolint:errcheck

	m, err := db.Store.GetMembership(ctx, "user-get", projID)
	if err != nil {
		t.Fatalf("GetMembership failed: %v", err)
	}
	if m.RoleName != "developer" {
		t.Errorf("expected role 'developer', got %q", m.RoleName)
	}
}

func TestUpdateMemberRole(t *testing.T) {
	db := setupTestDB(t)
	defer db.Cleanup()

	ctx := context.Background()
	_, projID, _ := setupMembershipEnv(t, db)

	devRole, _ := db.Store.GetRoleByName(ctx, "developer")
	adminRole, _ := db.Store.GetRoleByName(ctx, "admin")

	db.Store.AddMember(ctx, "user-upd", projID, devRole.ID) //nolint:errcheck

	updated, err := db.Store.UpdateMemberRole(ctx, "user-upd", projID, adminRole.ID)
	if err != nil {
		t.Fatalf("UpdateMemberRole failed: %v", err)
	}
	if updated.RoleName != "admin" {
		t.Errorf("expected role 'admin', got %q", updated.RoleName)
	}
}

func TestRemoveMember(t *testing.T) {
	db := setupTestDB(t)
	defer db.Cleanup()

	ctx := context.Background()
	_, projID, _ := setupMembershipEnv(t, db)

	ownerRole, _ := db.Store.GetRoleByName(ctx, "owner")
	db.Store.AddMember(ctx, "user-rm", projID, ownerRole.ID) //nolint:errcheck

	if err := db.Store.RemoveMember(ctx, "user-rm", projID); err != nil {
		t.Fatalf("RemoveMember failed: %v", err)
	}

	_, err := db.Store.GetMembership(ctx, "user-rm", projID)
	if err == nil {
		t.Error("expected error after removal, got nil")
	}
}

func TestEnvironmentAccessSetAndGet(t *testing.T) {
	db := setupTestDB(t)
	defer db.Cleanup()

	ctx := context.Background()
	_, projID, envID := setupMembershipEnv(t, db)

	devRole, _ := db.Store.GetRoleByName(ctx, "developer")
	m, _ := db.Store.AddMember(ctx, "user-env", projID, devRole.ID)

	ea, err := db.Store.SetEnvironmentAccess(ctx, m.ID, envID, true)
	if err != nil {
		t.Fatalf("SetEnvironmentAccess failed: %v", err)
	}
	if !ea.CanWrite {
		t.Error("expected can_write to be true")
	}

	accesses, err := db.Store.GetEnvironmentAccess(ctx, m.ID)
	if err != nil {
		t.Fatalf("GetEnvironmentAccess failed: %v", err)
	}
	if len(accesses) != 1 {
		t.Errorf("expected 1 access entry, got %d", len(accesses))
	}
	if accesses[0].EnvironmentID != envID {
		t.Errorf("expected environment_id %q, got %q", envID, accesses[0].EnvironmentID)
	}
}

func TestCheckEnvironmentAccess(t *testing.T) {
	db := setupTestDB(t)
	defer db.Cleanup()

	ctx := context.Background()
	_, projID, envID := setupMembershipEnv(t, db)

	ownerRole, _ := db.Store.GetRoleByName(ctx, "owner")
	devRole, _ := db.Store.GetRoleByName(ctx, "developer")

	db.Store.AddMember(ctx, "owner-user", projID, ownerRole.ID) //nolint:errcheck
	canRead, canWrite, err := db.Store.CheckEnvironmentAccess(ctx, "owner-user", envID)
	if err != nil {
		t.Fatalf("CheckEnvironmentAccess (owner) failed: %v", err)
	}
	if !canRead || !canWrite {
		t.Error("expected owner to have full access")
	}

	devMember, _ := db.Store.AddMember(ctx, "dev-user", projID, devRole.ID)
	canRead, canWrite, err = db.Store.CheckEnvironmentAccess(ctx, "dev-user", envID)
	if err != nil {
		t.Fatalf("CheckEnvironmentAccess (no access row) failed: %v", err)
	}
	if canRead || canWrite {
		t.Error("expected developer with no access row to have no access")
	}

	db.Store.SetEnvironmentAccess(ctx, devMember.ID, envID, false) //nolint:errcheck
	canRead, canWrite, err = db.Store.CheckEnvironmentAccess(ctx, "dev-user", envID)
	if err != nil {
		t.Fatalf("CheckEnvironmentAccess (read-only) failed: %v", err)
	}
	if !canRead {
		t.Error("expected canRead to be true")
	}
	if canWrite {
		t.Error("expected canWrite to be false")
	}
}

func TestEnvironmentAccessCascadeOnRemove(t *testing.T) {
	db := setupTestDB(t)
	defer db.Cleanup()

	ctx := context.Background()
	_, projID, envID := setupMembershipEnv(t, db)

	devRole, _ := db.Store.GetRoleByName(ctx, "developer")
	m, _ := db.Store.AddMember(ctx, "user-cascade", projID, devRole.ID)
	db.Store.SetEnvironmentAccess(ctx, m.ID, envID, true) //nolint:errcheck

	db.Store.RemoveMember(ctx, "user-cascade", projID) //nolint:errcheck

	accesses, err := db.Store.GetEnvironmentAccess(ctx, m.ID)
	if err != nil {
		t.Fatalf("GetEnvironmentAccess after removal failed: %v", err)
	}
	if len(accesses) != 0 {
		t.Errorf("expected 0 access entries after member removal, got %d", len(accesses))
	}
}
