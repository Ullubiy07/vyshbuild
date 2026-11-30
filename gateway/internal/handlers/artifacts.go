package handlers

import (
	"io"
	"net/http"

	"gateway/internal/domain"
)

func (h *Handler) GetArtifact(w http.ResponseWriter, r *http.Request) {
	id := domain.ArtifactID(r.PathValue("id"))

	response, err := h.submissionService.GetArtifact(r.Context(), id)
	if err != nil {
		h.logger.Error("Fetch artifact failed", "error", err)
		http.Error(w, "failed to fetch artifact", http.StatusBadGateway)
		return
	}
	defer response.Body.Close()

	if response.StatusCode >= 500 {
		h.logger.Error("Store returned an error", "status", response.StatusCode)
	} else if response.StatusCode < 400 {
		h.logger.Info("Serving artifact", "artifact_id", id)
	}

	w.Header().Set("Content-Type", response.ContentType)
	w.WriteHeader(response.StatusCode)
	if _, err := io.Copy(w, response.Body); err != nil {
		h.logger.Error("Write artifact response failed", "error", err)
	}
}
