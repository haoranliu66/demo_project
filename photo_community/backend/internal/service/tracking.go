package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"photo-community-backend/internal/domain/economy"
	"photo-community-backend/internal/domain/tracking"
	kafkaadapter "photo-community-backend/internal/kafka"
)

var ErrTrackingInvalidInput = errors.New("invalid tracking input")

const (
	MaxTrackingEvents = 100
	ShareReward       = 200
)

type TrackingService struct {
	producer        kafkaadapter.TrackingProducer
	economyProducer kafkaadapter.EconomyProducer
	now             func() time.Time
}

func NewTrackingService(producer kafkaadapter.TrackingProducer, economyProducer kafkaadapter.EconomyProducer) *TrackingService {
	return &TrackingService{producer: producer, economyProducer: economyProducer, now: time.Now}
}

func (s *TrackingService) PublishTrackingEvents(ctx context.Context, userID int64, events []tracking.TrackingEvent, deviceID, ip, traceID string) (int, error) {
	if userID <= 0 || len(events) == 0 || len(events) > MaxTrackingEvents {
		return 0, ErrTrackingInvalidInput
	}
	prepared := make([]tracking.TrackingEvent, 0, len(events))
	for _, event := range events {
		if strings.TrimSpace(event.EventID) == "" || strings.TrimSpace(event.EventType) == "" ||
			event.ResourceID <= 0 || event.Timestamp == 0 || !tracking.ValidEventType(event.EventType) {
			return 0, ErrTrackingInvalidInput
		}
		event.UserID = userID
		event.DeviceID = deviceID
		event.IP = ip
		event.TraceID = traceID
		prepared = append(prepared, event)
	}
	if err := s.producer.PublishTrackingEvents(ctx, prepared); err != nil {
		return 0, err
	}
	return len(prepared), nil
}

func (s *TrackingService) ProcessTrackingEvent(ctx context.Context, event tracking.TrackingEvent) error {
	if event.EventType != tracking.EventShare {
		return nil
	}
	if event.UserID <= 0 || event.ResourceID <= 0 {
		return ErrTrackingInvalidInput
	}
	at := s.now()
	if event.Timestamp > 0 {
		at = timestampToTime(event.Timestamp)
	}
	economyEvent := economy.EconomyEvent{
		EventID:     ShareRewardEventID(event.UserID, event.ResourceID, at),
		UserID:      event.UserID,
		ResourceID:  event.ResourceID,
		ActionType:  economy.ActionShareReward,
		PointsDelta: ShareReward,
		Timestamp:   at.Unix(),
		TraceID:     event.TraceID,
	}
	return s.economyProducer.PublishEconomyEvent(ctx, economyEvent)
}

func ShareRewardEventID(userID, resourceID int64, at time.Time) string {
	return fmt.Sprintf("share:%d:%d:%s", userID, resourceID, at.Format("20060102"))
}

func timestampToTime(timestamp int64) time.Time {
	if timestamp > 1_000_000_000_000 {
		return time.UnixMilli(timestamp)
	}
	return time.Unix(timestamp, 0)
}
