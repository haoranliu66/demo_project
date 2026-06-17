package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCORSPreflightAllowsConfiguredDevOrigin(t *testing.T) {
	t.Setenv("CORS_ALLOWED_ORIGINS", "")
	router := NewRouter()

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodOptions, "/api/v1/auth/register", nil)
	request.Header.Set("Origin", "http://127.0.0.1:5173")
	request.Header.Set("Access-Control-Request-Method", "POST")
	request.Header.Set("Access-Control-Request-Headers", "content-type,authorization,x-user-geo,x-device-id")

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusNoContent {
		t.Fatalf("expected status %d, got %d", http.StatusNoContent, recorder.Code)
	}
	if got := recorder.Header().Get("Access-Control-Allow-Origin"); got != "http://127.0.0.1:5173" {
		t.Fatalf("unexpected allow origin %q", got)
	}
	if got := recorder.Header().Get("Vary"); got != "Origin" {
		t.Fatalf("unexpected vary header %q", got)
	}
	if got := recorder.Header().Get("Access-Control-Allow-Credentials"); got != "true" {
		t.Fatalf("unexpected credentials header %q", got)
	}

	allowHeaders := recorder.Header().Get("Access-Control-Allow-Headers")
	for _, expected := range []string{"Authorization", "Content-Type", "X-User-Geo", "X-Device-ID"} {
		if !strings.Contains(allowHeaders, expected) {
			t.Fatalf("allow headers %q does not contain %q", allowHeaders, expected)
		}
	}

	allowMethods := recorder.Header().Get("Access-Control-Allow-Methods")
	for _, expected := range []string{"POST", "OPTIONS"} {
		if !strings.Contains(allowMethods, expected) {
			t.Fatalf("allow methods %q does not contain %q", allowMethods, expected)
		}
	}
}

func TestCORSPreflightSkipsDisallowedOrigin(t *testing.T) {
	t.Setenv("CORS_ALLOWED_ORIGINS", "http://127.0.0.1:5173")
	router := NewRouter()

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodOptions, "/api/v1/auth/register", nil)
	request.Header.Set("Origin", "http://evil.example")
	request.Header.Set("Access-Control-Request-Method", "POST")

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusNoContent {
		t.Fatalf("expected status %d, got %d", http.StatusNoContent, recorder.Code)
	}
	if got := recorder.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("unexpected allow origin for disallowed origin: %q", got)
	}
}
