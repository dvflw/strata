package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/mikekenway/strata/apps/server/internal/config"
	"github.com/mikekenway/strata/apps/server/internal/crypto"
	"github.com/mikekenway/strata/apps/server/internal/database"
	"github.com/mikekenway/strata/apps/server/internal/middleware"
	"github.com/mikekenway/strata/apps/server/internal/router"
	"github.com/mikekenway/strata/apps/server/internal/service"
	"github.com/mikekenway/strata/apps/server/internal/store"
	"github.com/mikekenway/strata/apps/server/migrations"
	"github.com/mikekenway/strata/packages/logging"
)

func main() {
	logger := logging.New(slog.LevelInfo)

	cfg, err := config.Load()
	if err != nil {
		logger.Error("loading config", "error", err)
		os.Exit(1)
	}

	ctx := context.Background()

	if err := database.Migrate(ctx, cfg.DatabaseURL, migrations.FS); err != nil {
		logger.Error("running migrations", "error", err)
		os.Exit(1)
	}

	pool, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("connecting to database", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	s := store.New(pool)
	enc := crypto.New(cfg.MasterKey)
	secretsSvc := service.NewSecrets(s, enc)
	auth := middleware.NewAuth(s, s)
	audit := middleware.NewAuditLogger(s)
	r := router.New(s, secretsSvc, auth, audit, cfg.WebURL)

	addr := fmt.Sprintf(":%d", cfg.Port)
	srv := &http.Server{
		Addr:    addr,
		Handler: r,
	}

	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		srv.Shutdown(shutdownCtx) //nolint:errcheck
	}()

	logger.Info("starting server", "addr", addr)
	if err := srv.ListenAndServe(); err != http.ErrServerClosed {
		logger.Error("server error", "error", err)
		os.Exit(1)
	}
}
