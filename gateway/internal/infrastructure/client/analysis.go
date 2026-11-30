package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"gateway/internal/domain"
	"gateway/internal/service"
)

type AnalysisClient struct {
	client http.Client
	url    string
}

func NewAnalysisClient(url string) *AnalysisClient {
	return &AnalysisClient{
		client: http.Client{Timeout: 10 * time.Second},
		url:    strings.TrimRight(url, "/"),
	}
}

func (c *AnalysisClient) AnalyzeSubmission(ctx context.Context, request service.AnalyzeSubmissionRequest) (service.Response, error) {
	body, err := json.Marshal(request)
	if err != nil {
		return service.Response{}, fmt.Errorf("encode analysis request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url+"/submissions", bytes.NewReader(body))
	if err != nil {
		return service.Response{}, fmt.Errorf("create analysis request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return service.Response{}, fmt.Errorf("send analysis request: %w", err)
	}
	return service.Response{Body: resp.Body, StatusCode: resp.StatusCode, ContentType: resp.Header.Get("Content-Type")}, nil
}

func (c *AnalysisClient) GetReport(ctx context.Context, submissionID domain.SubmissionID) (service.Response, error) {
	return c.get(ctx, "/reports/"+url.PathEscape(string(submissionID)))
}

func (c *AnalysisClient) FindReportsByAssignment(ctx context.Context, assignment string) (service.Response, error) {
	return c.get(ctx, "/assignments/"+url.PathEscape(assignment)+"/reports")
}

func (c *AnalysisClient) get(ctx context.Context, path string) (service.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.url+path, nil)
	if err != nil {
		return service.Response{}, fmt.Errorf("create report request: %w", err)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return service.Response{}, fmt.Errorf("fetch report: %w", err)
	}
	return service.Response{Body: resp.Body, StatusCode: resp.StatusCode, ContentType: resp.Header.Get("Content-Type")}, nil
}
