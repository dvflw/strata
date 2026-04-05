package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadReturnsEmptyConfigWhenMissing(t *testing.T) {
	dir := t.TempDir()
	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Server != "" {
		t.Errorf("expected empty server, got %q", cfg.Server)
	}
}

func TestSaveAndLoad(t *testing.T) {
	dir := t.TempDir()
	original := &Config{
		Server: "https://api.example.com",
		Defaults: Defaults{
			Project:     "my-project",
			Environment: "production",
		},
	}

	if err := Save(dir, original); err != nil {
		t.Fatalf("save failed: %v", err)
	}

	loaded, err := Load(dir)
	if err != nil {
		t.Fatalf("load failed: %v", err)
	}

	if loaded.Server != original.Server {
		t.Errorf("server mismatch: got %q, want %q", loaded.Server, original.Server)
	}
	if loaded.Defaults.Project != original.Defaults.Project {
		t.Errorf("project mismatch: got %q, want %q", loaded.Defaults.Project, original.Defaults.Project)
	}
	if loaded.Defaults.Environment != original.Defaults.Environment {
		t.Errorf("env mismatch: got %q, want %q", loaded.Defaults.Environment, original.Defaults.Environment)
	}
}

func TestConfigFilePermissions(t *testing.T) {
	dir := t.TempDir()
	if err := Save(dir, &Config{Server: "http://localhost"}); err != nil {
		t.Fatalf("save failed: %v", err)
	}

	info, err := os.Stat(filepath.Join(dir, "config.json"))
	if err != nil {
		t.Fatalf("stat failed: %v", err)
	}
	if info.Mode().Perm() != 0600 {
		t.Errorf("expected 0600 permissions, got %v", info.Mode().Perm())
	}
}

func TestSessionSaveAndLoad(t *testing.T) {
	dir := t.TempDir()
	token := "tok_abc123"

	if err := SaveSession(dir, token); err != nil {
		t.Fatalf("save session failed: %v", err)
	}

	loaded, err := LoadSession(dir)
	if err != nil {
		t.Fatalf("load session failed: %v", err)
	}
	if loaded != token {
		t.Errorf("token mismatch: got %q, want %q", loaded, token)
	}
}

func TestSessionFilePermissions(t *testing.T) {
	dir := t.TempDir()
	if err := SaveSession(dir, "tok_abc123"); err != nil {
		t.Fatalf("save failed: %v", err)
	}

	info, err := os.Stat(filepath.Join(dir, "session"))
	if err != nil {
		t.Fatalf("stat failed: %v", err)
	}
	if info.Mode().Perm() != 0600 {
		t.Errorf("expected 0600 permissions, got %v", info.Mode().Perm())
	}
}

func TestDeleteSession(t *testing.T) {
	dir := t.TempDir()
	if err := SaveSession(dir, "tok_abc123"); err != nil {
		t.Fatalf("save session failed: %v", err)
	}

	DeleteSession(dir)

	_, err := LoadSession(dir)
	if !os.IsNotExist(err) {
		t.Errorf("expected file-not-found error after delete, got: %v", err)
	}
}

func TestLoadSessionMissingFile(t *testing.T) {
	dir := t.TempDir()
	_, err := LoadSession(dir)
	if err == nil {
		t.Error("expected error when session file missing")
	}
}
