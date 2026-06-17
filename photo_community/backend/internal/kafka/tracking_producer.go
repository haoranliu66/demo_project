package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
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
	writer  *kafkago.Writer
	brokers []string
	topic   string
}

func NewTrackingProducer(cfg config.KafkaConfig) TrackingProducer {
	return &trackingProducer{
		writer: &kafkago.Writer{
			Addr:                   kafkago.TCP(cfg.Brokers...),
			Topic:                  TrackingEventsTopic,
			Balancer:               &kafkago.Hash{},
			RequiredAcks:           kafkago.RequireAll,
			WriteTimeout:           10 * time.Second,
			AllowAutoTopicCreation: true,
		},
		brokers: append([]string(nil), cfg.Brokers...),
		topic:   TrackingEventsTopic,
	}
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

	var err error
	for attempt := 1; attempt <= producerMaxAttempts; attempt++ {
		err = p.writer.WriteMessages(ctx, messages...)
		if err == nil {
			return nil
		}

		if attempt < producerMaxAttempts {
			timer := time.NewTimer(producerRetryBackoff)
			select {
			case <-ctx.Done():
				timer.Stop()
				err = ctx.Err()
				attempt = producerMaxAttempts
			case <-timer.C:
			}
		}
	}

	traceID := ""
	if len(events) > 0 {
		traceID = events[0].TraceID
	}
	log.Printf(
		"tracking publish failed trace_id=%s brokers=%s topic=%s count=%d err=%v",
		traceID,
		strings.Join(p.brokers, ","),
		p.topic,
		len(events),
		err,
	)
	return fmt.Errorf("publish tracking events: %w", err)
}

func (p *trackingProducer) Close() error {
	return p.writer.Close()
}
