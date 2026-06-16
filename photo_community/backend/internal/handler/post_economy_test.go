package handler_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	domainabac "photo-community-backend/internal/domain/abac"
	domainpost "photo-community-backend/internal/domain/post"
	domainuser "photo-community-backend/internal/domain/user"
	"photo-community-backend/internal/handler"
	"photo-community-backend/internal/server"
	"photo-community-backend/internal/service"

	"github.com/golang-jwt/jwt/v5"
)

type fakePostEconomyUseCase struct {
	post *domainpost.PostResource
	gets int
}

func (f *fakePostEconomyUseCase) Create(context.Context, domainpost.CreateInput) (*domainpost.PostResource, error) {
	return f.post, nil
}

func (f *fakePostEconomyUseCase) Update(context.Context, int64, int64, domainpost.UpdateInput) (*domainpost.PostResource, error) {
	return f.post, nil
}

func (f *fakePostEconomyUseCase) Publish(context.Context, int64, int64) (*domainpost.PostResource, error) {
	return f.post, nil
}

func (f *fakePostEconomyUseCase) PreparePublish(context.Context, int64, int64) (*domainpost.PostResource, error) {
	return f.post, nil
}

func (f *fakePostEconomyUseCase) CompletePublish(context.Context, int64, int64) (*domainpost.PostResource, error) {
	return f.post, nil
}

func (f *fakePostEconomyUseCase) Get(context.Context, int64, int64) (*domainpost.PostResource, error) {
	f.gets++
	return f.post, nil
}

func (f *fakePostEconomyUseCase) ListMine(context.Context, int64, string, int, int) (*domainpost.ListResult, error) {
	return &domainpost.ListResult{}, nil
}

func (f *fakePostEconomyUseCase) ListPublic(context.Context, int, int) (*domainpost.ListResult, error) {
	return &domainpost.ListResult{}, nil
}

type allowABAC struct {
	called bool
	err    error
}

func (a *allowABAC) CheckPostViewPermission(context.Context, int64, int64, service.RequestMeta) error {
	a.called = true
	return a.err
}

type fakeHandlerEconomy struct {
	publishErr error
	viewCalled bool
}

func TestPostDetailDoesNotReadPostWhenABACDenies(t *testing.T) {
	posts := &fakePostEconomyUseCase{post: &domainpost.PostResource{ID: 9, OwnerID: 1, Status: domainpost.StatusPublished}}
	abac := &allowABAC{err: domainabac.ErrForbidden}
	postHandler := handler.NewPostHandlerWithEconomy(posts, abac, nil)
	router := server.NewRouter(server.WithPosts(postHandler, "test-secret"))
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/v1/posts/9", nil)
	request.Header.Set("Authorization", "Bearer "+testJWT(t, 2))
	router.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusForbidden || !abac.called || posts.gets != 0 {
		t.Fatalf("unexpected flow status=%d abac=%v get_calls=%d body=%s", recorder.Code, abac.called, posts.gets, recorder.Body.String())
	}
}

func (f *fakeHandlerEconomy) PublishPostView(context.Context, int64, *domainpost.PostResource, string) error {
	f.viewCalled = true
	return f.publishErr
}

func (f *fakeHandlerEconomy) PublishPostPublish(context.Context, int64, int64, string) error {
	return f.publishErr
}

func TestPublishEconomyErrors(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
	}{
		{name: "insufficient points", err: domainabac.ErrInsufficientFunds, wantStatus: http.StatusPaymentRequired, wantCode: `"code":40210`},
		{name: "kafka failure", err: service.ErrEconomyPublishFailed, wantStatus: http.StatusServiceUnavailable, wantCode: `"code":50300`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			posts := &fakePostEconomyUseCase{post: &domainpost.PostResource{ID: 9, OwnerID: 2, Status: domainpost.StatusDraft}}
			postHandler := handler.NewPostHandlerWithEconomy(posts, nil, &fakeHandlerEconomy{publishErr: test.err})
			router := server.NewRouter(server.WithPosts(postHandler, "test-secret"))
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodPost, "/api/v1/posts/9/publish", nil)
			request.Header.Set("Authorization", "Bearer "+testJWT(t, 2))
			router.ServeHTTP(recorder, request)
			if recorder.Code != test.wantStatus || !strings.Contains(recorder.Body.String(), test.wantCode) {
				t.Fatalf("unexpected response %d: %s", recorder.Code, recorder.Body.String())
			}
		})
	}
}

func TestPaidViewPublishesAfterABAC(t *testing.T) {
	posts := &fakePostEconomyUseCase{post: &domainpost.PostResource{ID: 9, OwnerID: 1, Status: domainpost.StatusPublished, ReqPoints: 500}}
	abac := &allowABAC{}
	economy := &fakeHandlerEconomy{}
	postHandler := handler.NewPostHandlerWithEconomy(posts, abac, economy)
	router := server.NewRouter(server.WithPosts(postHandler, "test-secret"))
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/v1/posts/9", nil)
	request.Header.Set("Authorization", "Bearer "+testJWT(t, 2))
	router.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK || !abac.called || !economy.viewCalled {
		t.Fatalf("unexpected flow status=%d abac=%v economy=%v", recorder.Code, abac.called, economy.viewCalled)
	}
}

func testJWT(t *testing.T, userID int64) string {
	t.Helper()
	claims := domainuser.Claims{
		UserID: userID, Username: "creator",
		RegisteredClaims: jwt.RegisteredClaims{ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))},
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	return token
}
