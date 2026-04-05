package config_test

import (
	"testing"

	"github.com/mikekenway/strata/apps/server/internal/config"
)

func TestLoad_Defaults(t *testing.T) {
	t.Setenv("STRATA_MASTER_KEY", "dGVzdGtleS1leGFjdGx5LTMyLWJ5dGVzLWxvbmchISE=")
	t.Setenv("DATABASE_URL", "postgres://localhost:5432/strata_test")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Port != 8080 {
		t.Errorf("expected default port 8080, got %d", cfg.Port)
	}
	if cfg.DatabaseURL != "postgres://localhost:5432/strata_test" {
		t.Errorf("unexpected database URL: %s", cfg.DatabaseURL)
	}
	if len(cfg.MasterKey) != 32 {
		t.Errorf("expected 32-byte master key, got %d bytes", len(cfg.MasterKey))
	}
}

func TestLoad_MissingMasterKey(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost:5432/strata_test")
	_, err := config.Load()
	if err == nil {
		t.Fatal("expected error for missing master key")
	}
}

func TestLoad_MissingDatabaseURL(t *testing.T) {
	t.Setenv("STRATA_MASTER_KEY", "dGVzdGtleS1leGFjdGx5LTMyLWJ5dGVzLWxvbmchISE=")
	_, err := config.Load()
	if err == nil {
		t.Fatal("expected error for missing database URL")
	}
}

func TestLoad_InvalidBase64MasterKey(t *testing.T) {
	t.Setenv("STRATA_MASTER_KEY", "not-valid-base64!!!")
	t.Setenv("DATABASE_URL", "postgres://localhost:5432/strata_test")
	_, err := config.Load()
	if err == nil {
		t.Fatal("expected error for invalid base64 master key")
	}
}

func TestLoad_CustomPort(t *testing.T) {
	t.Setenv("STRATA_MASTER_KEY", "dGVzdGtleS1leGFjdGx5LTMyLWJ5dGVzLWxvbmchISE=")
	t.Setenv("DATABASE_URL", "postgres://localhost:5432/strata_test")
	t.Setenv("PORT", "3000")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Port != 3000 {
		t.Errorf("expected port 3000, got %d", cfg.Port)
	}
}
