package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"photo-community-backend/internal/domain/economy"
	"photo-community-backend/internal/domain/tracking"
)

type fakeTrackingProducer struct {
	events []tracking.TrackingEvent
	err    error
}

func (p *fakeTrackingProducer) PublishTrackingEvents(_ context.Context, events []tracking.TrackingEvent) error {
	if p.err != nil {
		return p.err
	}
	p.events = append(p.events, events...)
	return nil
}

func (p *fakeTrackingProducer) Close() error { return nil }

func TestPublishTrackingEventsFillsServerFields(t *testing.T) {
	producer := &fakeTrackingProducer{}
	service := NewTrackingService(producer, &fakeEconomyProducer{})
	accepted, err := service.PublishTrackingEvents(context.Background(), 42, []tracking.TrackingEvent{{
		EventID: "uuid-1", EventType: tracking.EventShare, ResourceID: 9, Timestamp: 1718445817000,
		Payload: map[string]any{"source": "post_detail"},
	}}, "device-1", "127.0.0.1", "trace-1")
	if err != nil {
		t.Fatal(err)
	}
	if accepted != 1 || len(producer.events) != 1 {
		t.Fatalf("unexpected accepted/events: %d %+v", accepted, producer.events)
	}
	event := producer.events[0]
	if event.UserID != 42 || event.DeviceID != "device-1" || event.IP != "127.0.0.1" || event.TraceID != "trace-1" {
		t.Fatalf("server fields were not filled: %+v", event)
	}
}

func TestPublishTrackingEventsValidation(t *testing.T) {
	service := NewTrackingService(&fakeTrackingProducer{}, &fakeEconomyProducer{})
	_, err := service.PublishTrackingEvents(context.Background(), 42, nil, "", "", "")
	if !errors.Is(err, ErrTrackingInvalidInput) {
		t.Fatalf("expected invalid input, got %v", err)
	}
	events := make([]tracking.TrackingEvent, MaxTrackingEvents+1)
	for index := range events {
		events[index] = tracking.TrackingEvent{EventID: "uuid", EventType: tracking.EventClick, ResourceID: 1, Timestamp: 1}
	}
	_, err = service.PublishTrackingEvents(context.Background(), 42, events, "", "", "")
	if !errors.Is(err, ErrTrackingInvalidInput) {
		t.Fatalf("expected invalid input, got %v", err)
	}
}

func TestProcessTrackingSharePublishesReward(t *testing.T) {
	economyProducer := &fakeEconomyProducer{}
	service := NewTrackingService(&fakeTrackingProducer{}, economyProducer)
	err := service.ProcessTrackingEvent(context.Background(), tracking.TrackingEvent{
		EventID: "share-event", UserID: 42, EventType: tracking.EventShare,
		ResourceID: 9, Timestamp: 1718445817000, TraceID: "trace-share",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(economyProducer.events) != 1 {
		t.Fatalf("expected one economy event, got %d", len(economyProducer.events))
	}
	event := economyProducer.events[0]
	if event.EventID != "share:42:9:20240615" || event.ActionType != economy.ActionShareReward ||
		event.PointsDelta != ShareReward || event.TraceID != "trace-share" {
		t.Fatalf("unexpected reward event: %+v", event)
	}
}

func TestShareRewardEventID(t *testing.T) {
	first := ShareRewardEventID(42, 9, time.Date(2026, 6, 16, 1, 0, 0, 0, time.UTC))
	second := ShareRewardEventID(42, 9, time.Date(2026, 6, 16, 23, 0, 0, 0, time.UTC))
	if first != second || first != "share:42:9:20260616" {
		t.Fatalf("unexpected IDs: %q %q", first, second)
	}
}
