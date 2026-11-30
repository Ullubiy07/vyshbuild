package service

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"analysis/internal/domain"
)

var (
	ErrInvalidRequest   = errors.New("invalid request")
	ErrReportNotFound   = errors.New("report not found")
	ErrStoreUnavailable = errors.New("store request failed")
)

type StoreResponseError struct {
	StatusCode int
	Message    string
}

func (e *StoreResponseError) Error() string {
	return fmt.Sprintf("store returned %d: %s", e.StatusCode, e.Message)
}

type AnalysisService struct {
	storeClient      StoreClient
	reportRepository ReportRepository
}

func NewAnalysisService(storeClient StoreClient, reportRepository ReportRepository) *AnalysisService {
	return &AnalysisService{
		storeClient:      storeClient,
		reportRepository: reportRepository,
	}
}

func (s *AnalysisService) AnalyzeSubmission(ctx context.Context, assignment, studentName string, artifactID domain.ArtifactID) (*domain.Report, error) {
	if strings.TrimSpace(assignment) == "" ||
		strings.TrimSpace(studentName) == "" ||
		strings.TrimSpace(string(artifactID)) == "" {
		return nil, fmt.Errorf("%w: assignment, student_name and artifact_id are required", ErrInvalidRequest)
	}

	report := domain.NewReport(assignment, studentName, artifactID)
	if err := s.reportRepository.SaveReport(report); err != nil {
		return nil, err
	}

	storeResp, err := s.storeClient.FetchArtifact(ctx, artifactID)
	if err != nil {
		return s.failReport(report, "failed to fetch artifact", fmt.Errorf("%w: %w", ErrStoreUnavailable, err))
	}
	defer storeResp.Body.Close()

	if storeResp.StatusCode < 200 || storeResp.StatusCode >= 300 {
		body, err := io.ReadAll(io.LimitReader(storeResp.Body, 64<<10))
		if err != nil {
			return s.failReport(report, "failed to read store response", fmt.Errorf("%w: %w", ErrStoreUnavailable, err))
		}

		message := strings.TrimSpace(string(body))
		if message == "" {
			message = "failed to fetch artifact"
		}

		storeErr := &StoreResponseError{
			StatusCode: storeResp.StatusCode,
			Message:    message,
		}
		return s.failReport(report, message, storeErr)
	}

	if _, err := bufio.NewReader(storeResp.Body).Peek(1); errors.Is(err, io.EOF) {
		report.Complete(false, "artifact is empty")
	} else if err != nil {
		return s.failReport(report, "failed to read artifact", fmt.Errorf("%w: %w", ErrStoreUnavailable, err))
	} else {
		report.Complete(true, "passed")
	}

	if err := s.reportRepository.SaveReport(report); err != nil {
		return report, err
	}
	return report, nil
}

func (s *AnalysisService) failReport(report *domain.Report, details string, cause error) (*domain.Report, error) {
	report.Fail(details)

	if err := s.reportRepository.SaveReport(report); err != nil {
		return report, fmt.Errorf("persist failed report after %v: %w", cause, err)
	}
	return report, cause
}

func (s *AnalysisService) GetReport(ctx context.Context, submissionID domain.SubmissionID) (*domain.Report, error) {
	if submissionID == "" || submissionID == "." || submissionID == ".." || strings.ContainsAny(string(submissionID), "/\\\x00") {
		return nil, fmt.Errorf("%w: invalid submission ID", ErrInvalidRequest)
	}
	return s.reportRepository.GetReport(ctx, submissionID)
}

func (s *AnalysisService) FindReportsByAssignment(ctx context.Context, assignment string) ([]domain.Report, error) {
	if strings.TrimSpace(assignment) == "" {
		return nil, fmt.Errorf("%w: assignment is required", ErrInvalidRequest)
	}
	return s.reportRepository.FindReportsByAssignment(ctx, assignment)
}
