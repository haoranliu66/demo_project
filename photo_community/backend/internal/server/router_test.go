package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"photo-community-backend/internal/middleware"
	"photo-community-backend/internal/response"
)

func TestRouterEndpoints(t *testing.T) {
	router := NewRouter()

	tests := []struct {
		name string
		path string
	}{
		{name: "health", path: "/healthz"},
		{name: "ping", path: "/api/v1/ping"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, tt.path, nil)

			router.ServeHTTP(recorder, request)

			if recorder.Code != http.StatusOK {
				t.Fatalf("expected status %d, got %d", http.StatusOK, recorder.Code)
			}

			traceID := recorder.Header().Get(middleware.TraceIDHeader)
			if traceID == "" {
				t.Fatal("expected trace ID response header")
			}

			var body response.Body
			if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if body.Code != 0 || body.Message != "success" {
				t.Fatalf("unexpected response: code=%d msg=%q", body.Code, body.Message)
			}
			if body.TraceID != traceID {
				t.Fatalf("body trace ID %q does not match header %q", body.TraceID, traceID)
			}
		})
	}
}
