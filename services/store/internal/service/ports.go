package service

import (
	"io"
	"time"

	"store/internal/domain"
)

type ArtifactRepository interface {
	StoreArtifact(content io.Reader) (domain.ArtifactID, error)
	GetArtifact(id domain.ArtifactID) (Artifact, error)
}

type Artifact struct {
	Content    io.ReadSeekCloser
	ModifiedAt time.Time
}
