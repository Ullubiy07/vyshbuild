package handler

import (
	"log/slog"

	"analysis/internal/service"
)

type Handler struct {
	logger  *slog.Logger
	service *service.AnalysisService
}

func NewHandler(logger *slog.Logger, service *service.AnalysisService) *Handler {
	return &Handler{
		logger:  logger,
		service: service,
	}
}
