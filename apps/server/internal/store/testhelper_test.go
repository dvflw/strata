package store_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mikekenway/strata/apps/server/internal/database"
	"github.com/mikekenway/strata/apps/server/internal/store"
	"github.com/mikekenway/strata/apps/server/migrations"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
)

type testDB struct {
	Pool    *pgxpool.Pool
	Store   *store.Store
	Cleanup func()
}

func setupTestDB(t *testing.T) *testDB {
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
		t.Fatalf("failed to start postgres container: %v", err)
	}

	connStr, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		container.Terminate(ctx) //nolint:errcheck
		t.Fatalf("failed to get connection string: %v", err)
	}

	if err := database.Migrate(ctx, connStr, migrations.FS); err != nil {
		container.Terminate(ctx) //nolint:errcheck
		t.Fatalf("failed to run migrations: %v", err)
	}

	pool, err := database.Connect(ctx, connStr)
	if err != nil {
		container.Terminate(ctx) //nolint:errcheck
		t.Fatalf("failed to connect to database: %v", err)
	}

	return &testDB{
		Pool:  pool,
		Store: store.New(pool),
		Cleanup: func() {
			pool.Close()
			container.Terminate(ctx) //nolint:errcheck
		},
	}
}
