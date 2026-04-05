package database_test

import (
	"context"
	"testing"

	"github.com/mikekenway/strata/apps/server/internal/database"
	"github.com/mikekenway/strata/apps/server/migrations"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

func TestMigrate(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	ctx := context.Background()

	container, err := postgres.Run(ctx,
		"postgres:17",
		postgres.WithDatabase("strata_test"),
		postgres.WithUsername("postgres"),
		postgres.WithPassword("postgres"),
		postgres.BasicWaitStrategies(),
	)
	if err != nil {
		t.Fatalf("failed to start postgres container: %v", err)
	}
	defer container.Terminate(ctx) //nolint:errcheck

	dsn, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("failed to get connection string: %v", err)
	}

	if err := database.Migrate(ctx, dsn, migrations.FS); err != nil {
		t.Fatalf("Migrate failed: %v", err)
	}

	pool, err := database.Connect(ctx, dsn)
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	defer pool.Close()

	expectedTables := []string{
		"organizations",
		"projects",
		"environments",
		"secrets",
		"roles",
		"memberships",
		"environment_access",
		"service_tokens",
		"oidc_policies",
		"audit_log",
	}

	for _, table := range expectedTables {
		var exists bool
		err := pool.QueryRow(ctx,
			"SELECT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_schema = 'public' AND table_name = $1)",
			table,
		).Scan(&exists)
		if err != nil {
			t.Fatalf("checking table %s: %v", table, err)
		}
		if !exists {
			t.Errorf("expected table %s to exist", table)
		}
	}

	var roleCount int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM roles").Scan(&roleCount); err != nil {
		t.Fatalf("counting roles: %v", err)
	}
	if roleCount != 4 {
		t.Errorf("expected 4 seeded roles, got %d", roleCount)
	}
}
