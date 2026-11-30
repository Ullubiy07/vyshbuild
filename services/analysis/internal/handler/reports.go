package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"analysis/internal/domain"
	"analysis/internal/service"
)

func (h *Handler) GetReport(w http.ResponseWriter, r *http.Request) {
	report, err := h.service.GetReport(r.Context(), domain.SubmissionID(r.PathValue("id")))
	if err != nil {
		if errors.Is(err, service.ErrInvalidRequest) {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		if errors.Is(err, service.ErrReportNotFound) {
			http.Error(w, "report not found", http.StatusNotFound)
			return
		}

		h.logger.Error("Get report failed", "error", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	h.logger.Info("Serving report", "submission_id", report.SubmissionID)

	w.Header().Set("Content-Type", "application/json")
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")

	if err := encoder.Encode(report); err != nil {
		h.logger.Error("Write report response failed", "error", err)
	}
}

func (h *Handler) FindReportsByAssignment(w http.ResponseWriter, r *http.Request) {
	assignment := r.PathValue("assignment_id")

	reports, err := h.service.FindReportsByAssignment(r.Context(), assignment)
	if err != nil {
		if errors.Is(err, service.ErrInvalidRequest) {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		h.logger.Error("Find reports by assignment failed", "error", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	h.logger.Info("Serving reports", "assignment", assignment, "count", len(reports))

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(reports); err != nil {
		h.logger.Error("Write reports response failed", "error", err)
	}
}
