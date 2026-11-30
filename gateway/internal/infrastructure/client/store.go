package client

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"gateway/internal/domain"
	"gateway/internal/service"
)

type StoreClient struct {
	client http.Client
	url    string
}

func NewStoreClient(url string) *StoreClient {
	return &StoreClient{
		client: http.Client{Timeout: 10 * time.Second},
		url:    strings.TrimRight(url, "/"),
	}
}

func (c *StoreClient) StoreArtifact(ctx context.Context, content io.Reader) (service.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url+"/artifacts", content)
	if err != nil {
		return service.Response{}, fmt.Errorf("create store request: %w", err)
	}
	req.Header.Set("Content-Type", "application/octet-stream")

	resp, err := c.client.Do(req)
	if err != nil {
		return service.Response{}, fmt.Errorf("send store request: %w", err)
	}
	return service.Response{Body: resp.Body, StatusCode: resp.StatusCode, ContentType: resp.Header.Get("Content-Type")}, nil
}

func (c *StoreClient) FetchArtifact(ctx context.Context, id domain.ArtifactID) (service.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.url+"/artifacts/"+url.PathEscape(string(id)), nil)
	if err != nil {
		return service.Response{}, fmt.Errorf("create artifact request: %w", err)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return service.Response{}, fmt.Errorf("fetch artifact: %w", err)
	}
	return service.Response{Body: resp.Body, StatusCode: resp.StatusCode, ContentType: resp.Header.Get("Content-Type")}, nil
}
