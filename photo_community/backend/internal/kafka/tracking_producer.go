package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"photo-community-backend/internal/config"
	"photo-community-backend/internal/domain/tracking"

	kafkago "github.com/segmentio/kafka-go"
)

const TrackingEventsTopic = "tracking_events"

type TrackingProducer interface {
	PublishTrackingEvents(ctx context.Context, events []tracking.TrackingEvent) error
	Close() error
}

type trackingProducer struct {
	writer *kafkago.Writer
}

func NewTrackingProducer(cfg config.KafkaConfig) TrackingProducer {
	return &trackingProducer{writer: &kafkago.Writer{
		Addr:                   kafkago.TCP(cfg.Brokers...),
		Topic:                  TrackingEventsTopic,
		Balancer:               &kafkago.Hash{},
		RequiredAcks:           kafkago.RequireAll,
		WriteTimeout:           10 * time.Second,
		AllowAutoTopicCreation: true,
	}}
}

func (p *trackingProducer) PublishTrackingEvents(ctx context.Context, events []tracking.TrackingEvent) error {
	messages := make([]kafkago.Message, 0, len(events))
	for _, event := range events {
		value, err := json.Marshal(event)
		if err != nil {
			return fmt.Errorf("marshal tracking event %s: %w", event.EventID, err)
		}
		messages = append(messages, kafkago.Message{Key: []byte(event.EventID), Value: value})
	}
	if len(messages) == 0 {
		return nil
	}
	if err := p.writer.WriteMessages(ctx, messages...); err != nil {
		return fmt.Errorf("publish tracking events: %w", err)
	}
	return nil
}

func (p *trackingProducer) Close() error {
	return p.writer.Close()
}
