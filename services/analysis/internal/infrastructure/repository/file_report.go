package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"analysis/internal/domain"
	"analysis/internal/service"
)

type FileReportRepository struct {
	storageDir string
}

func NewFileReportRepository(storageDir string) *FileReportRepository {
	return &FileReportRepository{storageDir: storageDir}
}

func (r *FileReportRepository) SaveReport(report *domain.Report) error {
	if err := os.MkdirAll(r.storageDir, 0750); err != nil {
		return fmt.Errorf("create reports directory: %w", err)
	}

	file, err := os.CreateTemp(r.storageDir, ".report-*")
	if err != nil {
		return fmt.Errorf("create temporary report: %w", err)
	}
	defer os.Remove(file.Name())
	defer file.Close()

	if err := file.Chmod(0644); err != nil {
		return fmt.Errorf("set report permissions: %w", err)
	}

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")

	if err := encoder.Encode(report); err != nil {
		return fmt.Errorf("encode report: %w", err)
	}

	if err := file.Close(); err != nil {
		return fmt.Errorf("close report: %w", err)
	}

	path := filepath.Join(r.storageDir, string(report.SubmissionID)+".json")
	if err := os.Rename(file.Name(), path); err != nil {
		return fmt.Errorf("save report: %w", err)
	}
	return nil
}

func (r *FileReportRepository) GetReport(ctx context.Context, submissionID domain.SubmissionID) (*domain.Report, error) {
	report, err := readReport(filepath.Join(r.storageDir, string(submissionID)+".json"))
	if errors.Is(err, os.ErrNotExist) {
		return nil, service.ErrReportNotFound
	}
	return report, err
}

func (r *FileReportRepository) FindReportsByAssignment(ctx context.Context, assignment string) ([]domain.Report, error) {
	reports := make([]domain.Report, 0)
	entries, err := os.ReadDir(r.storageDir)
	if errors.Is(err, os.ErrNotExist) {
		return reports, nil
	}
	if err != nil {
		return nil, fmt.Errorf("list reports: %w", err)
	}

	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		report, err := readReport(filepath.Join(r.storageDir, entry.Name()))
		if err != nil {
			return nil, err
		}

		if report.Assignment == assignment {
			reports = append(reports, *report)
		}
	}
	return reports, nil
}

func readReport(path string) (*domain.Report, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open report: %w", err)
	}
	defer file.Close()

	var report domain.Report
	if err := json.NewDecoder(file).Decode(&report); err != nil {
		return nil, fmt.Errorf("decode report %s: %w", filepath.Base(path), err)
	}
	return &report, nil
}
