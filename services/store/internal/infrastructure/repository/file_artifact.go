package repository

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"

	"store/internal/domain"
	"store/internal/service"
)

type FileArtifactRepository struct {
	logger     *slog.Logger
	storageDir string
}

func NewFileArtifactRepository(logger *slog.Logger, storageDir string) *FileArtifactRepository {
	return &FileArtifactRepository{
		logger:     logger,
		storageDir: storageDir,
	}
}

func (r *FileArtifactRepository) StoreArtifact(content io.Reader) (domain.ArtifactID, error) {
	file, err := os.CreateTemp(r.storageDir, ".upload-*")
	if err != nil {
		return "", fmt.Errorf("create temporary artifact: %w", err)
	}

	defer func() {
		if err := os.Remove(file.Name()); err != nil && !errors.Is(err, os.ErrNotExist) {
			r.logger.Warn("Remove temporary file failed", "error", err)
		}
	}()
	defer file.Close()

	if err := file.Chmod(0644); err != nil {
		return "", fmt.Errorf("set artifact permissions: %w", err)
	}

	hash := sha256.New()
	if _, err := io.Copy(io.MultiWriter(file, hash), content); err != nil {
		return "", fmt.Errorf("write artifact: %w", err)
	}

	if err := file.Close(); err != nil {
		return "", fmt.Errorf("close artifact: %w", err)
	}

	id := domain.ArtifactID(hex.EncodeToString(hash.Sum(nil)))
	path := filepath.Join(r.storageDir, string(id))
	if err := os.Rename(file.Name(), path); err != nil {
		return "", fmt.Errorf("save artifact: %w", err)
	}
	return id, nil
}

func (r *FileArtifactRepository) GetArtifact(id domain.ArtifactID) (service.Artifact, error) {
	file, err := os.Open(filepath.Join(r.storageDir, string(id)))
	if errors.Is(err, os.ErrNotExist) {
		return service.Artifact{}, service.ErrArtifactNotFound
	}
	if err != nil {
		return service.Artifact{}, fmt.Errorf("open artifact: %w", err)
	}

	info, err := file.Stat()
	if err != nil {
		file.Close()
		return service.Artifact{}, fmt.Errorf("read artifact metadata: %w", err)
	}
	return service.Artifact{
		Content:    file,
		ModifiedAt: info.ModTime(),
	}, nil
}
