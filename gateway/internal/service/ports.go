package service

import (
	"context"
	"io"

	"gateway/internal/domain"
)

type StoreClient interface {
	StoreArtifact(ctx context.Context, content io.Reader) (Response, error)
	FetchArtifact(ctx context.Context, id domain.ArtifactID) (Response, error)
}

type AnalysisClient interface {
	AnalyzeSubmission(ctx context.Context, request AnalyzeSubmissionRequest) (Response, error)
	GetReport(ctx context.Context, submissionID domain.SubmissionID) (Response, error)
	FindReportsByAssignment(ctx context.Context, assignment string) (Response, error)
}

type Response struct {
	Body        io.ReadCloser
	StatusCode  int
	ContentType string
}

type StoreArtifactResponse struct {
	ArtifactID domain.ArtifactID `json:"artifact_id"`
}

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
