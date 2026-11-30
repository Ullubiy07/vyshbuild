package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"gateway/internal/domain"
)

var ErrInvalidRequest = errors.New("invalid request")

type UpstreamResponseError struct {
	Service    string
	StatusCode int
	Message    string
}

func (e *UpstreamResponseError) Error() string {
	return fmt.Sprintf("%s returned %d: %s", e.Service, e.StatusCode, e.Message)
}

type SubmissionResult struct {
	SubmissionID domain.SubmissionID `json:"submission_id"`
	ArtifactID   domain.ArtifactID   `json:"artifact_id"`
	Success      bool                `json:"success"`
	Details      string              `json:"details"`
}

type SubmissionService struct {
	storeClient    StoreClient
	analysisClient AnalysisClient
}

func NewSubmissionService(storeClient StoreClient, analysisClient AnalysisClient) *SubmissionService {
	return &SubmissionService{
		storeClient:    storeClient,
		analysisClient: analysisClient,
	}
}

func (s *SubmissionService) CreateSubmission(ctx context.Context, studentName, assignment string, content io.Reader) (SubmissionResult, error) {
	if strings.TrimSpace(studentName) == "" || strings.TrimSpace(assignment) == "" {
		return SubmissionResult{}, fmt.Errorf("%w: student_name and assignment are required", ErrInvalidRequest)
	}

	storeResp, err := s.storeClient.StoreArtifact(ctx, content)
	if err != nil {
		return SubmissionResult{}, fmt.Errorf("store artifact: %w", err)
	}
	defer storeResp.Body.Close()

	if storeResp.StatusCode < 200 || storeResp.StatusCode >= 300 {
		return SubmissionResult{}, readResponseError("store", storeResp)
	}

	var artifact StoreArtifactResponse
	if err := json.NewDecoder(storeResp.Body).Decode(&artifact); err != nil {
		return SubmissionResult{}, fmt.Errorf("decode artifact response: %w", err)
	}
	if artifact.ArtifactID == "" {
		return SubmissionResult{}, errors.New("store returned an empty artifact ID")
	}

	request := AnalyzeSubmissionRequest{
		StudentName: studentName,
		Assignment:  assignment,
		ArtifactID:  artifact.ArtifactID,
	}
	analysisResp, err := s.analysisClient.AnalyzeSubmission(ctx, request)
	if err != nil {
		return SubmissionResult{}, fmt.Errorf("analyze submission: %w", err)
	}
	defer analysisResp.Body.Close()

	if analysisResp.StatusCode < 200 || analysisResp.StatusCode >= 300 {
		return SubmissionResult{}, readResponseError("analysis", analysisResp)
	}

	var report AnalyzeSubmissionResponse
	if err := json.NewDecoder(analysisResp.Body).Decode(&report); err != nil {
		return SubmissionResult{}, fmt.Errorf("decode analysis response: %w", err)
	}
	if report.SubmissionID == "" {
		return SubmissionResult{}, errors.New("analysis returned an empty submission ID")
	}
	return SubmissionResult{
		SubmissionID: report.SubmissionID,
		ArtifactID:   artifact.ArtifactID,
		Success:      report.Success,
		Details:      report.Details,
	}, nil
}

func (s *SubmissionService) GetReport(ctx context.Context, submissionID domain.SubmissionID) (Response, error) {
	return s.analysisClient.GetReport(ctx, submissionID)
}

func (s *SubmissionService) FindReportsByAssignment(ctx context.Context, assignment string) (Response, error) {
	return s.analysisClient.FindReportsByAssignment(ctx, assignment)
}

func (s *SubmissionService) GetArtifact(ctx context.Context, id domain.ArtifactID) (Response, error) {
	return s.storeClient.FetchArtifact(ctx, id)
}

func readResponseError(name string, response Response) error {
	body, err := io.ReadAll(io.LimitReader(response.Body, 64<<10))
	if err != nil {
		return fmt.Errorf("read %s error response: %w", name, err)
	}
	return &UpstreamResponseError{
		Service:    name,
		StatusCode: response.StatusCode,
		Message:    strings.TrimSpace(string(body)),
	}
}
