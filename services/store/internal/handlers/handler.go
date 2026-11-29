package handlers

import (
	"log/slog"

	"store/internal/service"
)

type Handler struct {
	logger          *slog.Logger
	artifactService *service.ArtifactService
}

func NewHandler(logger *slog.Logger, artifactService *service.ArtifactService) *Handler {
	return &Handler{
		logger:          logger,
		artifactService: artifactService,
	}
}
