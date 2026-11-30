package app

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"gateway/internal/service"
)

func newTestGateway(t *testing.T, storeHandler, analysisHandler http.HandlerFunc) http.Handler {
	t.Helper()

	store := httptest.NewServer(storeHandler)
	analysis := httptest.NewServer(analysisHandler)
	t.Cleanup(store.Close)
	t.Cleanup(analysis.Close)

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	application := NewApp(logger, Config{
		Port:        "8080",
		StoreURL:    store.URL,
		AnalysisURL: analysis.URL,
	})
	return application.server.Handler
}

func submissionRequest(t *testing.T, student, assignment string, content []byte, includeFile bool) *http.Request {
	t.Helper()

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	if err := writer.WriteField("student_name", student); err != nil {
		t.Fatal(err)
	}
	if err := writer.WriteField("assignment", assignment); err != nil {
		t.Fatal(err)
	}
	if includeFile {
		file, err := writer.CreateFormFile("file", "project.zip")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := file.Write(content); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	request := httptest.NewRequest(http.MethodPost, "/submissions", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	return request
}

func TestCreateSubmissionStoresFileAndAnalyzesIt(t *testing.T) {
	// Arrange
	content := []byte{0, 1, 255, '\n'}
	student := "Ullubiy Saygitov"
	assignment := "ДЗ 1"

	gateway := newTestGateway(t,
		func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost || r.URL.Path != "/artifacts" {
				t.Errorf("unexpected Store request: %s %s", r.Method, r.URL.Path)
			}
			if r.Header.Get("Content-Type") != "application/octet-stream" {
				t.Error("Store did not receive a binary upload")
			}

			body, err := io.ReadAll(r.Body)
			if err != nil || !bytes.Equal(body, content) {
				t.Errorf("Store received %v, want %v; error = %v", body, content, err)
			}

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_, _ = io.WriteString(w, `{"artifact_id":"artifact-123"}`)
		},
		func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost || r.URL.Path != "/submissions" {
				t.Errorf("unexpected Analysis request: %s %s", r.Method, r.URL.Path)
			}

			var request service.AnalyzeSubmissionRequest
			if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
				t.Errorf("decode forwarded submission: %v", err)
			}
			if request.StudentName != student || request.Assignment != assignment || request.ArtifactID != "artifact-123" {
				t.Errorf("unexpected forwarded submission: %+v", request)
			}

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_, _ = io.WriteString(w, `{"submission_id":"submission-123","success":false,"details":"check failed"}`)
		},
	)
	request := submissionRequest(t, student, assignment, content, true)
	response := httptest.NewRecorder()

	// Act
	gateway.ServeHTTP(response, request)

	// Assert
	if response.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201: %s", response.Code, response.Body.String())
	}

	var result service.SubmissionResult
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode submission response: %v", err)
	}
	if result.SubmissionID != "submission-123" || result.ArtifactID != "artifact-123" {
		t.Errorf("unexpected submission identifiers: %+v", result)
	}
	if result.Success || result.Details != "check failed" {
		t.Errorf("analysis result was not preserved: %+v", result)
	}
	if location := response.Header().Get("Location"); location != "/reports/submission-123" {
		t.Errorf("unexpected Location: %q", location)
	}
}

func TestCreateSubmissionRejectsMissingFields(t *testing.T) {
	tests := []struct {
		name        string
		student     string
		assignment  string
		includeFile bool
	}{
		{name: "missing student", assignment: "hw-1", includeFile: true},
		{name: "missing assignment", student: "Student", includeFile: true},
		{name: "missing file", student: "Student", assignment: "hw-1"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			unexpectedCall := func(w http.ResponseWriter, r *http.Request) {
				t.Errorf("invalid submission reached an upstream service: %s", r.URL.Path)
				w.WriteHeader(http.StatusInternalServerError)
			}
			gateway := newTestGateway(t, unexpectedCall, unexpectedCall)
			request := submissionRequest(t, tt.student, tt.assignment, []byte("source"), tt.includeFile)
			response := httptest.NewRecorder()

			// Act
			gateway.ServeHTTP(response, request)

			// Assert
			if response.Code != http.StatusBadRequest {
				t.Errorf("status = %d, want 400", response.Code)
			}
		})
	}
}

func TestCreateSubmissionStopsWhenStoreFails(t *testing.T) {
	// Arrange
	gateway := newTestGateway(t,
		func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "storage unavailable", http.StatusServiceUnavailable)
		},
		func(w http.ResponseWriter, r *http.Request) {
			t.Error("Analysis was called after Store failed")
			w.WriteHeader(http.StatusInternalServerError)
		},
	)
	request := submissionRequest(t, "Student", "hw-1", []byte("source"), true)
	response := httptest.NewRecorder()

	// Act
	gateway.ServeHTTP(response, request)

	// Assert
	if response.Code != http.StatusServiceUnavailable {
		t.Errorf("status = %d, want 503", response.Code)
	}
	if response.Body.String() != "storage unavailable\n" {
		t.Errorf("unexpected error message: %q", response.Body.String())
	}
}

func TestCreateSubmissionHandlesUnavailableServices(t *testing.T) {
	for _, unavailable := range []string{"store", "analysis"} {
		t.Run(unavailable, func(t *testing.T) {
			// Arrange
			store := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = io.WriteString(w, `{"artifact_id":"artifact-123"}`)
			}))
			defer store.Close()

			analysis := httptest.NewServer(http.NotFoundHandler())
			defer analysis.Close()

			if unavailable == "store" {
				store.Close()
			} else {
				analysis.Close()
			}

			logger := slog.New(slog.NewTextHandler(io.Discard, nil))
			application := NewApp(logger, Config{Port: "8080", StoreURL: store.URL, AnalysisURL: analysis.URL})
			request := submissionRequest(t, "Student", "hw-1", []byte("source"), true)
			response := httptest.NewRecorder()

			// Act
			application.server.Handler.ServeHTTP(response, request)

			// Assert
			if response.Code != http.StatusBadGateway {
				t.Errorf("status = %d, want 502: %s", response.Code, response.Body.String())
			}
		})
	}
}

func TestGetRoutesForwardResponses(t *testing.T) {
	tests := []struct {
		name        string
		path        string
		status      int
		body        string
		contentType string
	}{
		{
			name:        "report",
			path:        "/reports/submission-123",
			status:      http.StatusOK,
			body:        `{"submission_id":"submission-123"}`,
			contentType: "application/json",
		},
		{
			name:        "assignment reports",
			path:        "/assignments/" + url.PathEscape("ДЗ 1") + "/reports",
			status:      http.StatusOK,
			body:        `[]`,
			contentType: "application/json",
		},
		{
			name:        "missing report",
			path:        "/reports/missing",
			status:      http.StatusNotFound,
			body:        "report not found\n",
			contentType: "text/plain; charset=utf-8",
		},
		{
			name:        "artifact",
			path:        "/artifacts/artifact-123",
			status:      http.StatusOK,
			body:        "\x00\xffsource",
			contentType: "application/octet-stream",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			upstream := func(w http.ResponseWriter, r *http.Request) {
				if r.URL.EscapedPath() != tt.path {
					t.Errorf("forwarded path = %q, want %q", r.URL.EscapedPath(), tt.path)
				}

				w.Header().Set("Content-Type", tt.contentType)
				w.WriteHeader(tt.status)
				_, _ = io.WriteString(w, tt.body)
			}
			gateway := newTestGateway(t, upstream, upstream)
			request := httptest.NewRequest(http.MethodGet, tt.path, nil)
			response := httptest.NewRecorder()

			// Act
			gateway.ServeHTTP(response, request)

			// Assert
			if response.Code != tt.status {
				t.Errorf("status = %d, want %d", response.Code, tt.status)
			}
			if response.Body.String() != tt.body {
				t.Errorf("response body = %q, want %q", response.Body.String(), tt.body)
			}
			if contentType := response.Header().Get("Content-Type"); contentType != tt.contentType {
				t.Errorf("content type = %q, want %q", contentType, tt.contentType)
			}
		})
	}
}

func TestDashboardAssetsAreServed(t *testing.T) {
	tests := []struct {
		name        string
		path        string
		wantType    string
		wantContent string
	}{
		{
			name:        "dashboard",
			path:        "/",
			wantType:    "text/html",
			wantContent: "Отчёты по заданию",
		},
		{
			name:        "styles",
			path:        "/styles.css",
			wantType:    "text/css",
			wantContent: ".reports-panel",
		},
		{
			name:        "script",
			path:        "/app.mjs",
			wantType:    "javascript",
			wantContent: "/assignments/",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			logger := slog.New(slog.NewTextHandler(io.Discard, nil))
			application := NewApp(logger, Config{Port: "8080", StoreURL: "http://unused", AnalysisURL: "http://unused"})
			request := httptest.NewRequest(http.MethodGet, tt.path, nil)
			response := httptest.NewRecorder()

			// Act
			application.server.Handler.ServeHTTP(response, request)

			// Assert
			if response.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200", response.Code)
			}
			if contentType := response.Header().Get("Content-Type"); !strings.Contains(contentType, tt.wantType) {
				t.Errorf("content type = %q, want %q", contentType, tt.wantType)
			}
			if !strings.Contains(response.Body.String(), tt.wantContent) {
				t.Errorf("response does not contain %q", tt.wantContent)
			}
		})
	}
}
