package handler_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	domainuser "photo-community-backend/internal/domain/user"
	"photo-community-backend/internal/handler"
	"photo-community-backend/internal/middleware"
	"photo-community-backend/internal/server"
	"photo-community-backend/internal/service"
)

type fakeAuthUseCase struct{}

func (fakeAuthUseCase) Register(context.Context, string, string) (*domainuser.Account, error) {
	return &domainuser.Account{ID: 9007199254740993, Username: "creator", Status: 1, PointsBalance: 10000}, nil
}

func (fakeAuthUseCase) Login(context.Context, string, string) (*service.LoginResult, error) {
	return &service.LoginResult{Token: "token", TokenType: "Bearer", ExpiresIn: 86400}, nil
}

func (fakeAuthUseCase) Me(context.Context, int64) (*domainuser.Account, error) {
	return &domainuser.Account{ID: 9007199254740993, Username: "creator", Status: 1, PointsBalance: 10000}, nil
}

func TestRegisterSerializesInt64AsStrings(t *testing.T) {
	authHandler := handler.NewAuthHandler(fakeAuthUseCase{})
	router := server.NewRouter(server.WithAuth(authHandler, "test-secret"))
	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader(`{"username":"creator","password":"password123"}`))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", recorder.Code, recorder.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	content := recorder.Body.String()
	if !strings.Contains(content, `"id":"9007199254740993"`) || !strings.Contains(content, `"points_balance":"10000"`) {
		t.Fatalf("int64 fields were not strings: %s", content)
	}
	if recorder.Header().Get(middleware.TraceIDHeader) == "" {
		t.Fatal("expected trace ID")
	}
}
