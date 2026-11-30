package client

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"analysis/internal/domain"
	"analysis/internal/service"
)

type StoreClient struct {
	client *http.Client
	url    string
}

func NewStoreClient(url string) *StoreClient {
	return &StoreClient{
		client: &http.Client{
			Timeout: time.Second * 10,
		},
		url: url,
	}
}

func (c *StoreClient) FetchArtifact(ctx context.Context, artifactID domain.ArtifactID) (service.StoreResponse, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.url+"/artifacts/"+string(artifactID), nil)
	if err != nil {
		return service.StoreResponse{}, fmt.Errorf("create request: %w", err)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return service.StoreResponse{}, fmt.Errorf("send http request: %w", err)
	}

	res := service.StoreResponse{StatusCode: resp.StatusCode, Body: resp.Body}
	return res, nil
}
