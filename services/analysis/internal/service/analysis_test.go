package service_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"analysis/internal/domain"
	"analysis/internal/infrastructure/repository"
	"analysis/internal/service"
)

type storeClientStub struct {
	fetchArtifact func(context.Context, domain.ArtifactID) (service.StoreResponse, error)
}

func (c storeClientStub) FetchArtifact(ctx context.Context, artifactID domain.ArtifactID) (service.StoreResponse, error) {
	return c.fetchArtifact(ctx, artifactID)
}

func TestAnalyzeSubmissionCompletesReport(t *testing.T) {
	tests := []struct {
		name        string
		content     string
		wantSuccess bool
		wantDetails string
	}{
		{
			name:        "nonempty artifact",
			content:     "source code",
			wantSuccess: true,
			wantDetails: "passed",
		},
		{
			name:        "empty artifact",
			content:     "",
			wantSuccess: false,
			wantDetails: "artifact is empty",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			ctx := context.Background()
			reports := repository.NewFileReportRepository(t.TempDir())
			store := storeClientStub{
				fetchArtifact: func(context.Context, domain.ArtifactID) (service.StoreResponse, error) {
					return service.StoreResponse{
						StatusCode: http.StatusOK,
						Body:       io.NopCloser(strings.NewReader(tt.content)),
					}, nil
				},
			}
			analysis := service.NewAnalysisService(store, reports)

			// Act
			report, err := analysis.AnalyzeSubmission(ctx, "hw-1", "Student", "artifact")

			// Assert
			if err != nil {
				t.Fatalf("analyze submission: %v", err)
			}
			if report.Status != domain.StatusCompleted {
				t.Errorf("status = %q, want %q", report.Status, domain.StatusCompleted)
			}
			if report.Success != tt.wantSuccess {
				t.Errorf("success = %v, want %v", report.Success, tt.wantSuccess)
			}
			if report.Details != tt.wantDetails {
				t.Errorf("details = %q, want %q", report.Details, tt.wantDetails)
			}

			stored, err := reports.GetReport(ctx, report.SubmissionID)
			if err != nil {
				t.Fatalf("read saved report: %v", err)
			}
			if stored.Status != report.Status || stored.Success != report.Success || stored.Details != report.Details {
				t.Errorf("saved result differs from returned result: %+v", stored)
			}
		})
	}
}

func TestAnalyzeSubmissionSavesPendingReportBeforeFetching(t *testing.T) {
	// Arrange
	ctx := context.Background()
	reports := repository.NewFileReportRepository(t.TempDir())

	var reportsDuringFetch []domain.Report
	var readErr error
	store := storeClientStub{
		fetchArtifact: func(ctx context.Context, artifactID domain.ArtifactID) (service.StoreResponse, error) {
			reportsDuringFetch, readErr = reports.FindReportsByAssignment(ctx, "hw-1")

			return service.StoreResponse{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader("source code")),
			}, nil
		},
	}
	analysis := service.NewAnalysisService(store, reports)

	// Act
	report, err := analysis.AnalyzeSubmission(ctx, "hw-1", "Student", "artifact")

	// Assert
	if err != nil {
		t.Fatalf("analyze submission: %v", err)
	}
	if readErr != nil {
		t.Fatalf("read reports during fetch: %v", readErr)
	}
	if len(reportsDuringFetch) != 1 {
		t.Fatalf("reports during fetch = %d, want 1", len(reportsDuringFetch))
	}

	pending := reportsDuringFetch[0]
	if pending.Status != domain.StatusPending {
		t.Errorf("status during fetch = %q, want %q", pending.Status, domain.StatusPending)
	}
	if pending.SubmissionID != report.SubmissionID {
		t.Errorf("saved pending report belongs to another submission")
	}
}

func TestAnalyzeSubmissionSavesFailureWhenArtifactNotFound(t *testing.T) {
	// Arrange
	ctx := context.Background()
	reports := repository.NewFileReportRepository(t.TempDir())
	store := storeClientStub{
		fetchArtifact: func(context.Context, domain.ArtifactID) (service.StoreResponse, error) {
			return service.StoreResponse{
				StatusCode: http.StatusNotFound,
				Body:       io.NopCloser(strings.NewReader("artifact not found\n")),
			}, nil
		},
	}
	analysis := service.NewAnalysisService(store, reports)

	// Act
	report, err := analysis.AnalyzeSubmission(ctx, "hw-1", "Student", "missing")

	// Assert
	storeErr, ok := errors.AsType[*service.StoreResponseError](err)
	if !ok {
		t.Fatalf("error = %v, want StoreResponseError", err)
	}
	if storeErr.StatusCode != http.StatusNotFound {
		t.Errorf("store status = %d, want 404", storeErr.StatusCode)
	}
	if report == nil {
		t.Fatal("failed report was not returned")
	}

	stored, err := reports.GetReport(ctx, report.SubmissionID)
	if err != nil {
		t.Fatalf("read saved report: %v", err)
	}
	if stored.Status != domain.StatusFailed || stored.Details != "artifact not found" {
		t.Errorf("unexpected saved failure: %+v", stored)
	}
}

func TestAnalyzeSubmissionSavesFailureWhenStoreUnavailable(t *testing.T) {
	// Arrange
	ctx := context.Background()
	reports := repository.NewFileReportRepository(t.TempDir())
	store := storeClientStub{
		fetchArtifact: func(context.Context, domain.ArtifactID) (service.StoreResponse, error) {
			return service.StoreResponse{}, errors.New("connection refused")
		},
	}
	analysis := service.NewAnalysisService(store, reports)

	// Act
	report, err := analysis.AnalyzeSubmission(ctx, "hw-1", "Student", "artifact")

	// Assert
	if !errors.Is(err, service.ErrStoreUnavailable) {
		t.Fatalf("error = %v, want ErrStoreUnavailable", err)
	}
	if report == nil {
		t.Fatal("failed report was not returned")
	}

	stored, err := reports.GetReport(ctx, report.SubmissionID)
	if err != nil {
		t.Fatalf("read saved report: %v", err)
	}
	if stored.Status != domain.StatusFailed {
		t.Errorf("saved status = %q, want %q", stored.Status, domain.StatusFailed)
	}
}

func TestGetReportReadsSavedReport(t *testing.T) {
	// Arrange
	ctx := context.Background()
	dir := t.TempDir()
	reports := repository.NewFileReportRepository(dir)
	expected := domain.NewReport("hw-1", "Student", "artifact")
	expected.Complete(true, "passed")
	if err := reports.SaveReport(expected); err != nil {
		t.Fatalf("prepare saved report: %v", err)
	}

	freshRepository := repository.NewFileReportRepository(dir)
	analysis := service.NewAnalysisService(storeClientStub{}, freshRepository)

	// Act
	actual, err := analysis.GetReport(ctx, expected.SubmissionID)

	// Assert
	if err != nil {
		t.Fatalf("get report: %v", err)
	}
	if actual.SubmissionID != expected.SubmissionID || actual.ArtifactID != expected.ArtifactID {
		t.Errorf("unexpected report identity: %+v", actual)
	}
	if actual.Assignment != expected.Assignment || actual.StudentName != expected.StudentName {
		t.Errorf("unexpected submission metadata: %+v", actual)
	}
	if actual.Status != expected.Status || actual.Success != expected.Success || actual.Details != expected.Details {
		t.Errorf("unexpected saved result: %+v", actual)
	}
}

func TestGetReportErrors(t *testing.T) {
	tests := []struct {
		name         string
		submissionID domain.SubmissionID
		wantError    error
	}{
		{
			name:         "ID contains a path",
			submissionID: "../outside",
			wantError:    service.ErrInvalidRequest,
		},
		{
			name:         "report does not exist",
			submissionID: "missing",
			wantError:    service.ErrReportNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			reports := repository.NewFileReportRepository(t.TempDir())
			analysis := service.NewAnalysisService(storeClientStub{}, reports)

			// Act
			_, err := analysis.GetReport(context.Background(), tt.submissionID)

			// Assert
			if !errors.Is(err, tt.wantError) {
				t.Errorf("error = %v, want %v", err, tt.wantError)
			}
		})
	}
}

func TestAnalyzeSubmissionRejectsMissingAssignment(t *testing.T) {
	// Arrange
	reports := repository.NewFileReportRepository(t.TempDir())
	analysis := service.NewAnalysisService(storeClientStub{}, reports)

	// Act
	_, err := analysis.AnalyzeSubmission(context.Background(), "", "Student", "artifact")

	// Assert
	if !errors.Is(err, service.ErrInvalidRequest) {
		t.Errorf("error = %v, want ErrInvalidRequest", err)
	}
}

func TestAnalyzeSubmissionStopsWhenReportCannotBeSaved(t *testing.T) {
	// Arrange
	storagePath := filepath.Join(t.TempDir(), "not-a-directory")
	if err := os.WriteFile(storagePath, []byte("file"), 0600); err != nil {
		t.Fatalf("prepare blocked storage path: %v", err)
	}

	fetchCalled := false
	store := storeClientStub{
		fetchArtifact: func(context.Context, domain.ArtifactID) (service.StoreResponse, error) {
			fetchCalled = true
			return service.StoreResponse{}, errors.New("unexpected fetch")
		},
	}
	reports := repository.NewFileReportRepository(storagePath)
	analysis := service.NewAnalysisService(store, reports)

	// Act
	report, err := analysis.AnalyzeSubmission(context.Background(), "hw-1", "Student", "artifact")

	// Assert
	if err == nil {
		t.Fatal("expected storage error")
	}
	if report != nil {
		t.Error("unsaved submission must not be returned as a saved report")
	}
	if fetchCalled {
		t.Error("Store was called before saving the pending report")
	}
}

func TestFindReportsByAssignment(t *testing.T) {
	tests := []struct {
		assignment string
		wantCount  int
	}{
		{assignment: "hw-1", wantCount: 2},
		{assignment: "hw-2", wantCount: 1},
		{assignment: "hw-3", wantCount: 0},
	}

	for _, tt := range tests {
		t.Run(tt.assignment, func(t *testing.T) {
			// Arrange
			ctx := context.Background()
			reports := repository.NewFileReportRepository(t.TempDir())
			for _, assignment := range []string{"hw-1", "hw-1", "hw-2"} {
				report := domain.NewReport(assignment, "Student", "artifact")
				if err := reports.SaveReport(report); err != nil {
					t.Fatalf("prepare report: %v", err)
				}
			}
			analysis := service.NewAnalysisService(storeClientStub{}, reports)

			// Act
			found, err := analysis.FindReportsByAssignment(ctx, tt.assignment)

			// Assert
			if err != nil {
				t.Fatalf("find reports: %v", err)
			}
			if found == nil {
				t.Fatal("expected a list, got nil")
			}
			if len(found) != tt.wantCount {
				t.Errorf("report count = %d, want %d", len(found), tt.wantCount)
			}
			for _, report := range found {
				if report.Assignment != tt.assignment {
					t.Errorf("report belongs to %q, want %q", report.Assignment, tt.assignment)
				}
			}
		})
	}
}
