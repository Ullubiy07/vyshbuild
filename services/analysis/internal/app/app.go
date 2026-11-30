package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"analysis/internal/handler"
	"analysis/internal/infrastructure/client"
	"analysis/internal/infrastructure/repository"
	"analysis/internal/service"
)

type Config struct {
	StorageDir string
	Port       string
	StoreURL   string
}

type App struct {
	server *http.Server
	logger *slog.Logger
	config Config
}

func NewApp(logger *slog.Logger, config Config) *App {
	mux := http.NewServeMux()
	storeClient := client.NewStoreClient(config.StoreURL)
	reportRepository := repository.NewFileReportRepository(config.StorageDir)
	analysisService := service.NewAnalysisService(storeClient, reportRepository)
	h := handler.NewHandler(logger, analysisService)

	mux.HandleFunc("POST /submissions", h.AnalyzeSubmission)
	mux.HandleFunc("GET /reports/{id}", h.GetReport)
	mux.HandleFunc("GET /assignments/{assignment_id}/reports", h.FindReportsByAssignment)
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
