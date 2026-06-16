package handler_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"photo-community-backend/internal/domain/tracking"
	"photo-community-backend/internal/handler"
	kafkaadapter "photo-community-backend/internal/kafka"
	"photo-community-backend/internal/server"
	"photo-community-backend/internal/service"
)

type fakeTrackingProducerForHandler struct {
	events []tracking.TrackingEvent
}

func (p *fakeTrackingProducerForHandler) PublishTrackingEvents(_ context.Context, events []tracking.TrackingEvent) error {
	p.events = append(p.events, events...)
	return nil
}

func (p *fakeTrackingProducerForHandler) Close() error { return nil }

var _ kafkaadapter.TrackingProducer = (*fakeTrackingProducerForHandler)(nil)

func TestTrackingEventsEndpointValidation(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{name: "empty events", body: `{"events":[]}`},
		{name: "too many events", body: trackingBody(101)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			producer := &fakeTrackingProducerForHandler{}
			trackingService := service.NewTrackingService(producer, nil)
			trackingHandler := handler.NewTrackingHandler(trackingService)
			router := server.NewRouter(server.WithTracking(trackingHandler, "test-secret"))

			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodPost, "/api/v1/tracking/events", strings.NewReader(tt.body))
			request.Header.Set("Content-Type", "application/json")
			request.Header.Set("Authorization", "Bearer "+testJWT(t, 42))
			router.ServeHTTP(recorder, request)

			if recorder.Code != http.StatusBadRequest || !strings.Contains(recorder.Body.String(), `"code":40001`) {
				t.Fatalf("expected 40001, got %d: %s", recorder.Code, recorder.Body.String())
			}
		})
	}
}

func TestTrackingEventsEndpointAccepted(t *testing.T) {
	producer := &fakeTrackingProducerForHandler{}
	trackingService := service.NewTrackingService(producer, nil)
	trackingHandler := handler.NewTrackingHandler(trackingService)
	router := server.NewRouter(server.WithTracking(trackingHandler, "test-secret"))

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/api/v1/tracking/events", strings.NewReader(trackingBody(2)))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer "+testJWT(t, 42))
	request.Header.Set("X-Device-ID", "device-1")
	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), `"code":20000`) || !strings.Contains(recorder.Body.String(), `"accepted":2`) {
		t.Fatalf("expected accepted response, got %d: %s", recorder.Code, recorder.Body.String())
	}
	if len(producer.events) != 2 || producer.events[0].UserID != 42 || producer.events[0].DeviceID != "device-1" {
		t.Fatalf("unexpected published events: %+v", producer.events)
	}
}

func trackingBody(count int) string {
	builder := strings.Builder{}
	builder.WriteString(`{"events":[`)
	for i := 0; i < count; i++ {
		if i > 0 {
			builder.WriteByte(',')
		}
		builder.WriteString(`{"event_id":"uuid-`)
		builder.WriteString(string(rune('a' + i%26)))
		builder.WriteString(`","event_type":"SHARE","resource_id":"9","timestamp":1718445817000}`)
	}
	builder.WriteString(`]}`)
	return builder.String()
}
