package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Config struct {
	Server   string   `json:"server"`
	Defaults Defaults `json:"defaults"`
}

type Defaults struct {
	Project     string `json:"project"`
	Environment string `json:"environment"`
}

func Dir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(".config", "strata")
	}
	return filepath.Join(home, ".config", "strata")
}

func Load(dir string) (*Config, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}

	data, err := os.ReadFile(filepath.Join(dir, "config.json"))
	if err != nil {
		if os.IsNotExist(err) {
			return &Config{}, nil
		}
		return nil, err
	}

	cfg := &Config{}
	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

func Save(dir string, cfg *Config) error {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filepath.Join(dir, "config.json"), data, 0600)
}

func SaveSession(dir, token string) error {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "session"), []byte(token), 0600)
}

func LoadSession(dir string) (string, error) {
	data, err := os.ReadFile(filepath.Join(dir, "session"))
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func DeleteSession(dir string) {
	os.Remove(filepath.Join(dir, "session")) //nolint:errcheck
}
