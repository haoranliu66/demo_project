package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	redismock "github.com/go-redis/redismock/v9"
	"github.com/redis/go-redis/v9"
)

func TestRateLimitBlocksAfterLimit(t *testing.T) {
	gin.SetMode(gin.TestMode)
	client, mock := redismock.NewClientMock()
	mock.ExpectIncr("rate:test").SetVal(1)
	mock.ExpectExpire("rate:test", time.Minute).SetVal(true)
	mock.ExpectIncr("rate:test").SetVal(2)

	router := gin.New()
	router.Use(TraceID(), RateLimit(client, 1, time.Minute, func(*gin.Context) string { return "rate:test" }))
	router.GET("/limited", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"ok": true}) })

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/limited", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("expected first request allowed, got %d", recorder.Code)
	}

	recorder = httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/limited", nil))
	if recorder.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429, got %d", recorder.Code)
	}
	var body map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["code"].(float64) != 42900 || body["trace_id"] == "" {
		t.Fatalf("unexpected response: %s", recorder.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestRateLimitAllowsOnRedisError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	client, mock := redismock.NewClientMock()
	mock.ExpectIncr("rate:test").SetErr(redis.Nil)

	router := gin.New()
	router.Use(RateLimit(client, 1, time.Minute, func(*gin.Context) string { return "rate:test" }))
	router.GET("/limited", func(c *gin.Context) { c.Status(http.StatusOK) })

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/limited", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("expected request allowed, got %d", recorder.Code)
	}
}
