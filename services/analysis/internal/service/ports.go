package service

import (
	"context"
	"io"

	"analysis/internal/domain"
)

type StoreClient interface {
	FetchArtifact(ctx context.Context, artifactID domain.ArtifactID) (StoreResponse, error)
}

type StoreResponse struct {
	Body       io.ReadCloser
	StatusCode int
}

type ReportRepository interface {
	SaveReport(report *domain.Report) error
	GetReport(ctx context.Context, submissionID domain.SubmissionID) (*domain.Report, error)
	FindReportsByAssignment(ctx context.Context, assignment string) ([]domain.Report, error)
}
