package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"gateway/internal/service"
)

const (
	maxArtifactSizeBytes = 64 << 20
	maxArtifactSizeMiB   = maxArtifactSizeBytes / (1 << 20)
)

func (h *Handler) CreateSubmission(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()

	r.Body = http.MaxBytesReader(w, r.Body, maxArtifactSizeBytes+(1<<20))
	err := r.ParseMultipartForm(8 << 20)
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	if err != nil {
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			http.Error(w, "submission is too large", http.StatusRequestEntityTooLarge)
			return
		}

		http.Error(w, "expected multipart/form-data", http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "file is required", http.StatusBadRequest)
		return
	}
	defer file.Close()

	if header.Size > maxArtifactSizeBytes {
		message := fmt.Sprintf("artifact exceeds %d MiB limit", maxArtifactSizeMiB)
		http.Error(w, message, http.StatusRequestEntityTooLarge)
		return
	}

	studentName := r.PostForm.Get("student_name")
	assignment := r.PostForm.Get("assignment")
	result, err := h.submissionService.CreateSubmission(ctx, studentName, assignment, file)
	if err != nil {
		if errors.Is(err, service.ErrInvalidRequest) {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		if upstreamErr, ok := errors.AsType[*service.UpstreamResponseError](err); ok {
			if upstreamErr.StatusCode >= 500 {
				h.logger.Error("Service returned an error", "service", upstreamErr.Service, "error", err)
			}

			http.Error(w, upstreamErr.Message, upstreamErr.StatusCode)
			return
		}

		h.logger.Error("Create submission failed", "error", err)
		http.Error(w, "failed to process submission", http.StatusBadGateway)
		return
	}

	h.logger.Info("Submission created",
		"submission_id", result.SubmissionID,
		"assignment", assignment,
		"success", result.Success,
	)

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Location", "/reports/"+string(result.SubmissionID))
	w.WriteHeader(http.StatusCreated)

	if err := json.NewEncoder(w).Encode(result); err != nil {
		h.logger.Error("Write submission response failed", "error", err)
	}
}
