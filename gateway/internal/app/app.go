package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"gateway/internal/handlers"
	"gateway/internal/infrastructure/client"
	"gateway/internal/service"
	"gateway/internal/web"
)

type Config struct {
	Port        string
	StoreURL    string
	AnalysisURL string
}

type App struct {
	server *http.Server
	logger *slog.Logger
}

func NewApp(logger *slog.Logger, config Config) *App {
	mux := http.NewServeMux()

	storeClient := client.NewStoreClient(config.StoreURL)
	analysisClient := client.NewAnalysisClient(config.AnalysisURL)
	submissionService := service.NewSubmissionService(storeClient, analysisClient)
	h := handlers.NewHandler(logger, submissionService)

	mux.HandleFunc("POST /submissions", h.CreateSubmission)
	mux.HandleFunc("GET /reports/{id}", h.GetReport)
	mux.HandleFunc("GET /assignments/{assignment}/reports", h.FindReportsByAssignment)
	mux.HandleFunc("GET /artifacts/{id}", h.GetArtifact)

	dashboard := web.Handler()
	mux.Handle("GET /{$}", dashboard)
	mux.Handle("GET /styles.css", dashboard)
	mux.Handle("GET /app.mjs", dashboard)

	server := http.Server{
		Addr:              ":" + config.Port,
		Handler:           mux,
		ReadHeaderTimeout: time.Second * 5,
		ReadTimeout:       time.Second * 30,
		WriteTimeout:      time.Second * 30,
		IdleTimeout:       time.Second * 60,
	}
	return &App{
		server: &server,
		logger: logger,
	}
}

func (a *App) Start() error {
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
