package config

import (
	"encoding/base64"
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	Port        int
	DatabaseURL string
	MasterKey   []byte
	WebURL      string
}

func Load() (*Config, error) {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}

	masterKeyB64 := os.Getenv("STRATA_MASTER_KEY")
	if masterKeyB64 == "" {
		return nil, fmt.Errorf("STRATA_MASTER_KEY is required")
	}

	masterKey, err := base64.StdEncoding.DecodeString(masterKeyB64)
	if err != nil {
		return nil, fmt.Errorf("STRATA_MASTER_KEY must be valid base64: %w", err)
	}
	if len(masterKey) != 32 {
		return nil, fmt.Errorf("STRATA_MASTER_KEY must decode to exactly 32 bytes, got %d", len(masterKey))
	}

	port := 8080
	if p := os.Getenv("PORT"); p != "" {
		port, err = strconv.Atoi(p)
		if err != nil {
			return nil, fmt.Errorf("PORT must be a number: %w", err)
		}
	}

	webURL := os.Getenv("STRATA_WEB_URL")
	if webURL == "" {
		webURL = "http://localhost:3000"
	}

	return &Config{
		Port:        port,
		DatabaseURL: dbURL,
		MasterKey:   masterKey,
		WebURL:      webURL,
	}, nil
}
