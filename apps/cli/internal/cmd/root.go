package cmd

import (
	"fmt"
	"os"

	"github.com/mikekenway/strata/apps/cli/internal/api"
	"github.com/mikekenway/strata/apps/cli/internal/config"
)

type App struct {
	Config    *config.Config
	ConfigDir string
}

func NewApp() (*App, error) {
	dir := config.Dir()
	cfg, err := config.Load(dir)
	if err != nil {
		return nil, fmt.Errorf("loading config: %w", err)
	}
	return &App{
		Config:    cfg,
		ConfigDir: dir,
	}, nil
}

func (app *App) RequireServer() error {
	if app.Config.Server == "" {
		return fmt.Errorf("no server configured — run: strata config server <url>")
	}
	return nil
}

func (app *App) RequireSession() (string, error) {
	token, err := config.LoadSession(app.ConfigDir)
	if err != nil || token == "" {
		return "", fmt.Errorf("not logged in — run: strata auth login")
	}
	return token, nil
}

func (app *App) SaveConfig() error {
	return config.Save(app.ConfigDir, app.Config)
}

func (app *App) NewClient() (*api.Client, error) {
	if err := app.RequireServer(); err != nil {
		return nil, err
	}
	token, err := app.RequireSession()
	if err != nil {
		return nil, err
	}
	return api.New(app.Config.Server, token), nil
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "error: "+format+"\n", args...)
	os.Exit(1)
}
