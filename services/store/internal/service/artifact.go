package service

import (
	"encoding/hex"
	"errors"
	"io"

	"store/internal/domain"
)

var (
	ErrArtifactNotFound  = errors.New("artifact not found")
	ErrInvalidArtifactID = errors.New("invalid artifact ID")
)

type ArtifactService struct {
	artifactRepository ArtifactRepository
}

func NewArtifactService(artifactRepository ArtifactRepository) *ArtifactService {
	return &ArtifactService{
		artifactRepository: artifactRepository,
	}
}

func (s *ArtifactService) StoreArtifact(content io.Reader) (domain.ArtifactID, error) {
	return s.artifactRepository.StoreArtifact(content)
}

func (s *ArtifactService) GetArtifact(id domain.ArtifactID) (Artifact, error) {
	if _, err := hex.DecodeString(string(id)); len(id) != 64 || err != nil {
		return Artifact{}, ErrInvalidArtifactID
	}
	return s.artifactRepository.GetArtifact(id)
}
