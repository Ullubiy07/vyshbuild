package handlers

import (
	"io"
	"net/http"

	"gateway/internal/domain"
)

func (h *Handler) GetReport(w http.ResponseWriter, r *http.Request) {
	id := domain.SubmissionID(r.PathValue("id"))

	response, err := h.submissionService.GetReport(r.Context(), id)
	if err != nil {
		h.logger.Error("Get report failed", "error", err)
		http.Error(w, "failed to fetch report", http.StatusBadGateway)
		return
	}
	defer response.Body.Close()

	if response.StatusCode >= 500 {
		h.logger.Error("Analysis returned an error", "status", response.StatusCode)
	} else if response.StatusCode < 400 {
		h.logger.Info("Serving report", "submission_id", id)
	}

	w.Header().Set("Content-Type", response.ContentType)
	w.WriteHeader(response.StatusCode)
	if _, err := io.Copy(w, response.Body); err != nil {
		h.logger.Error("Write report response failed", "error", err)
	}
}

func (h *Handler) FindReportsByAssignment(w http.ResponseWriter, r *http.Request) {
	assignment := r.PathValue("assignment")

	response, err := h.submissionService.FindReportsByAssignment(r.Context(), assignment)
	if err != nil {
		h.logger.Error("Find reports by assignment failed", "error", err)
		http.Error(w, "failed to fetch reports", http.StatusBadGateway)
		return
	}
	defer response.Body.Close()

	if response.StatusCode >= 500 {
		h.logger.Error("Analysis returned an error", "status", response.StatusCode)
	} else if response.StatusCode < 400 {
		h.logger.Info("Serving reports", "assignment", assignment)
	}

	w.Header().Set("Content-Type", response.ContentType)
	w.WriteHeader(response.StatusCode)
	if _, err := io.Copy(w, response.Body); err != nil {
		h.logger.Error("Write reports response failed", "error", err)
	}
}
