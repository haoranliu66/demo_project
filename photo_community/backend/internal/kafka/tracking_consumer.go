package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"photo-community-backend/internal/config"
	"photo-community-backend/internal/domain/tracking"

	kafkago "github.com/segmentio/kafka-go"
)

const TrackingConsumerGroupID = "photo-tracking-consumer"

type TrackingEventProcessor interface {
	ProcessTrackingEvent(ctx context.Context, event tracking.TrackingEvent) error
}

type TrackingConsumer struct {
	reader    *kafkago.Reader
	processor TrackingEventProcessor
}

func NewTrackingConsumer(cfg config.KafkaConfig, processor TrackingEventProcessor) *TrackingConsumer {
	return &TrackingConsumer{
		reader: kafkago.NewReader(kafkago.ReaderConfig{
			Brokers: cfg.Brokers, Topic: TrackingEventsTopic,
			GroupID: TrackingConsumerGroupID, MinBytes: 1, MaxBytes: 10e6,
			MaxWait: time.Second, StartOffset: kafkago.FirstOffset,
		}),
		processor: processor,
	}
}

func (c *TrackingConsumer) Run(ctx context.Context) error {
	for {
		message, err := c.reader.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return fmt.Errorf("fetch tracking event: %w", err)
		}
		var event tracking.TrackingEvent
		if err := json.Unmarshal(message.Value, &event); err != nil {
			log.Printf("discard malformed tracking event at offset %d: %v", message.Offset, err)
			if err := c.reader.CommitMessages(ctx, message); err != nil {
				return fmt.Errorf("commit malformed tracking event: %w", err)
			}
			continue
		}
		if err := c.processor.ProcessTrackingEvent(ctx, event); err != nil {
			return fmt.Errorf("process tracking event %s: %w", event.EventID, err)
		}
		if err := c.reader.CommitMessages(ctx, message); err != nil {
			return fmt.Errorf("commit tracking event %s: %w", event.EventID, err)
		}
	}
}

func (c *TrackingConsumer) Close() error {
	return c.reader.Close()
}
