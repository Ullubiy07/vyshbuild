package handlers

import (
	"log/slog"

	"gateway/internal/service"
)

type Handler struct {
	logger            *slog.Logger
	submissionService *service.SubmissionService
}

func NewHandler(logger *slog.Logger, submissionService *service.SubmissionService) *Handler {
	return &Handler{
		logger:            logger,
		submissionService: submissionService,
	}
}
