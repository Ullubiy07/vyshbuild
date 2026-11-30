package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"analysis/internal/domain"
	"analysis/internal/service"
)

type AnalyzeSubmissionRequest struct {
	Assignment  string            `json:"assignment"`
	ArtifactID  domain.ArtifactID `json:"artifact_id"`
	StudentName string            `json:"student_name"`
}

type AnalyzeSubmissionResponse struct {
	SubmissionID domain.SubmissionID `json:"submission_id"`
	Success      bool                `json:"success"`
	Details      string              `json:"details"`
}

func (h *Handler) AnalyzeSubmission(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var req AnalyzeSubmissionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	report, err := h.service.AnalyzeSubmission(ctx, req.Assignment, req.StudentName, req.ArtifactID)
	if err != nil {
		if report != nil {
			w.Header().Set("Location", "/reports/"+string(report.SubmissionID))
		}

		if errors.Is(err, service.ErrInvalidRequest) {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		if storeErr, ok := errors.AsType[*service.StoreResponseError](err); ok {
			if storeErr.StatusCode >= 500 {
				h.logger.Error("Store returned an error", "status", storeErr.StatusCode, "message", storeErr.Message)
			}

			http.Error(w, storeErr.Message, storeErr.StatusCode)
			return
		}

		if errors.Is(err, service.ErrStoreUnavailable) {
			h.logger.Error("Fetch artifact failed", "error", err)
			http.Error(w, "failed to fetch artifact", http.StatusBadGateway)
			return
		}

		h.logger.Error("Analyze submission failed", "error", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	h.logger.Info("Submission analyzed",
		"submission_id", report.SubmissionID,
		"assignment", report.Assignment,
		"success", report.Success,
	)

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Location", "/reports/"+string(report.SubmissionID))
	w.WriteHeader(http.StatusCreated)

	resp := AnalyzeSubmissionResponse{
		SubmissionID: report.SubmissionID,
		Success:      report.Success,
		Details:      report.Details,
	}

	if err := json.NewEncoder(w).Encode(resp); err != nil {
		h.logger.Error("Write response failed", "error", err)
	}
}
