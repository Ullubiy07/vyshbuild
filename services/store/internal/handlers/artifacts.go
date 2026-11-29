package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"store/internal/domain"
	"store/internal/service"
)

const (
	maxArtifactSizeBytes = 64 << 20 // 64 MiB
	maxArtifactSizeMiB   = maxArtifactSizeBytes / (1 << 20)
)

type StoreArtifactResponse struct {
	ArtifactID domain.ArtifactID `json:"artifact_id"`
}

func (h *Handler) StoreArtifact(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxArtifactSizeBytes)

	id, err := h.artifactService.StoreArtifact(r.Body)
	if err != nil {
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			message := fmt.Sprintf("artifact exceeds %d MiB limit", maxArtifactSizeMiB)
			http.Error(w, message, http.StatusRequestEntityTooLarge)
			return
		}

		h.logger.Error("Store artifact failed", "error", err)
		http.Error(w, "failed to store artifact", http.StatusInternalServerError)
		return
	}

	h.logger.Info("Artifact stored", "artifact_id", id)

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Location", "/artifacts/"+string(id))
	w.WriteHeader(http.StatusCreated)

	if err := json.NewEncoder(w).Encode(StoreArtifactResponse{ArtifactID: id}); err != nil {
		h.logger.Error("Write response failed", "error", err)
	}
}

func (h *Handler) GetArtifact(w http.ResponseWriter, r *http.Request) {
	id := domain.ArtifactID(r.PathValue("id"))

	artifact, err := h.artifactService.GetArtifact(id)
	if err != nil {
		if errors.Is(err, service.ErrInvalidArtifactID) {
			http.Error(w, "invalid artifact ID", http.StatusBadRequest)
			return
		}

		if errors.Is(err, service.ErrArtifactNotFound) {
			http.Error(w, "artifact not found", http.StatusNotFound)
			return
		}

		h.logger.Error("Get artifact failed", "artifact_id", id, "error", err)
		http.Error(w, "failed to read artifact", http.StatusInternalServerError)
		return
	}
	defer artifact.Content.Close()

	w.Header().Set("Content-Type", "application/octet-stream")
	h.logger.Info("Serving artifact", "artifact_id", id)

	http.ServeContent(w, r, string(id), artifact.ModifiedAt, artifact.Content)
}
