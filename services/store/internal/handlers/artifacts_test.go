package handlers

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"store/internal/domain"
	"store/internal/infrastructure/repository"
	"store/internal/service"
)

func testMux(dir string) *http.ServeMux {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	artifactRepository := repository.NewFileArtifactRepository(logger, dir)
	artifactService := service.NewArtifactService(artifactRepository)
	handler := NewHandler(logger, artifactService)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /artifacts", handler.StoreArtifact)
	mux.HandleFunc("GET /artifacts/{id}", handler.GetArtifact)
	return mux
}

func TestStoreArtifactSavesFile(t *testing.T) {
	// Arrange
	dir := t.TempDir()
	mux := testMux(dir)
	content := []byte{0, 1, 2, 255, '\n'}
	request := httptest.NewRequest(http.MethodPost, "/artifacts", bytes.NewReader(content))
	request.Header.Set("Content-Type", "application/octet-stream")
	response := httptest.NewRecorder()

	// Act
	mux.ServeHTTP(response, request)

	// Assert
	if response.Code != http.StatusCreated {
		t.Fatalf("upload status = %d, want 201: %s", response.Code, response.Body.String())
	}

	var result StoreArtifactResponse
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode upload response: %v", err)
	}
	if result.ArtifactID == "" {
		t.Fatal("artifact ID is empty")
	}
	if location := response.Header().Get("Location"); location != "/artifacts/"+string(result.ArtifactID) {
		t.Errorf("unexpected Location: %q", location)
	}

	stored, err := os.ReadFile(filepath.Join(dir, string(result.ArtifactID)))
	if err != nil {
		t.Fatalf("read saved artifact: %v", err)
	}
	if !bytes.Equal(stored, content) {
		t.Errorf("saved bytes = %v, want %v", stored, content)
	}
}

func TestGetArtifactReadsFileAfterHandlerRestart(t *testing.T) {
	// Arrange
	dir := t.TempDir()
	content := []byte{0, 1, 2, 255, '\n'}
	upload := httptest.NewRecorder()
	uploadRequest := httptest.NewRequest(http.MethodPost, "/artifacts", bytes.NewReader(content))
	testMux(dir).ServeHTTP(upload, uploadRequest)
	if upload.Code != http.StatusCreated {
		t.Fatalf("prepare artifact: status %d", upload.Code)
	}

	var result StoreArtifactResponse
	if err := json.Unmarshal(upload.Body.Bytes(), &result); err != nil {
		t.Fatalf("prepare artifact ID: %v", err)
	}

	freshMux := testMux(dir)
	request := httptest.NewRequest(http.MethodGet, "/artifacts/"+string(result.ArtifactID), nil)
	response := httptest.NewRecorder()

	// Act
	freshMux.ServeHTTP(response, request)

	// Assert
	if response.Code != http.StatusOK {
		t.Fatalf("download status = %d, want 200", response.Code)
	}
	if !bytes.Equal(response.Body.Bytes(), content) {
		t.Errorf("downloaded bytes = %v, want %v", response.Body.Bytes(), content)
	}
	if contentType := response.Header().Get("Content-Type"); contentType != "application/octet-stream" {
		t.Errorf("content type = %q, want application/octet-stream", contentType)
	}
}

func TestGetArtifactErrors(t *testing.T) {
	tests := []struct {
		name       string
		id         domain.ArtifactID
		wantStatus int
	}{
		{
			name:       "invalid ID",
			id:         "not-an-id",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "non-hex ID",
			id:         domain.ArtifactID(strings.Repeat("z", 64)),
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "missing artifact",
			id:         domain.ArtifactID(strings.Repeat("0", 64)),
			wantStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			mux := testMux(t.TempDir())
			request := httptest.NewRequest(http.MethodGet, "/artifacts/"+string(tt.id), nil)
			response := httptest.NewRecorder()

			// Act
			mux.ServeHTTP(response, request)

			// Assert
			if response.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", response.Code, tt.wantStatus)
			}
		})
	}
}

func TestOversizedArtifactLeavesNoFile(t *testing.T) {
	// Arrange
	dir := t.TempDir()
	mux := testMux(dir)
	body := io.LimitReader(zeroReader{}, maxArtifactSizeBytes+1)
	request := httptest.NewRequest(http.MethodPost, "/artifacts", body)
	response := httptest.NewRecorder()

	// Act
	mux.ServeHTTP(response, request)

	// Assert
	if response.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want 413", response.Code)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("inspect storage directory: %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("partial upload left files: %v", entries)
	}
}

type zeroReader struct{}

func (zeroReader) Read(p []byte) (int, error) {
	clear(p)
	return len(p), nil
}
