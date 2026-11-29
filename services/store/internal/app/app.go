package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"store/internal/handlers"
	"store/internal/infrastructure/repository"
	"store/internal/service"
)

type Config struct {
	StorageDir string
	Port       string
}

type App struct {
	server *http.Server
	logger *slog.Logger
	config Config
}

func NewApp(logger *slog.Logger, config Config) *App {
	mux := http.NewServeMux()
	artifactRepository := repository.NewFileArtifactRepository(logger, config.StorageDir)
	artifactService := service.NewArtifactService(artifactRepository)
	h := handlers.NewHandler(logger, artifactService)
	mux.HandleFunc("POST /artifacts", h.StoreArtifact)
	mux.HandleFunc("GET /artifacts/{id}", h.GetArtifact)
	return &App{
		server: &http.Server{
			Addr:              ":" + config.Port,
			Handler:           mux,
			ReadHeaderTimeout: 5 * time.Second,
			ReadTimeout:       30 * time.Second,
			WriteTimeout:      30 * time.Second,
			IdleTimeout:       60 * time.Second,
		},
		logger: logger,
		config: config,
	}
}

func (a *App) Start() error {
	if err := os.MkdirAll(a.config.StorageDir, 0750); err != nil {
		return fmt.Errorf("create storage directory: %w", err)
	}
	a.logger.Info(fmt.Sprintf("Starting server on %s", a.server.Addr))
	if err := a.server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("listen and serve failed: %w", err)
	}
	return nil
}

func (a *App) Shutdown() error {
	a.logger.Info("Shutting down server")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := a.server.Shutdown(ctx); err != nil {
		return fmt.Errorf("server shutdown failed: %w", err)
	}
	return nil
}
