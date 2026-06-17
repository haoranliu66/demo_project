package kafka

import (
	"context"
	"encoding/json"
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
	topic     string
	groupID   string
}

func NewTrackingConsumer(cfg config.KafkaConfig, processor TrackingEventProcessor) *TrackingConsumer {
	return &TrackingConsumer{
		reader: kafkago.NewReader(kafkago.ReaderConfig{
			Brokers: cfg.Brokers, Topic: TrackingEventsTopic,
			GroupID: TrackingConsumerGroupID, MinBytes: 1, MaxBytes: 10e6,
			MaxWait: time.Second, StartOffset: kafkago.FirstOffset,
		}),
		processor: processor,
		topic:     TrackingEventsTopic,
		groupID:   TrackingConsumerGroupID,
	}
}

func (c *TrackingConsumer) Run(ctx context.Context) error {
	backoff := time.Duration(0)
	for {
		message, err := c.reader.FetchMessage(ctx)
		if err != nil {
			if isContextDone(ctx, err) {
				return nil
			}
			backoff = nextBackoff(backoff)
			log.Printf("consumer fetch failed topic=%s group=%s err=%v backoff=%s", c.topic, c.groupID, err, backoff)
			if !sleepBackoff(ctx, backoff) {
				return nil
			}
			continue
		}
		backoff = 0

		var event tracking.TrackingEvent
		if err := json.Unmarshal(message.Value, &event); err != nil {
			log.Printf("discard malformed tracking event topic=%s group=%s offset=%d err=%v", c.topic, c.groupID, message.Offset, err)
			if err := c.reader.CommitMessages(ctx, message); err != nil {
				log.Printf("commit malformed tracking event failed topic=%s group=%s offset=%d err=%v", c.topic, c.groupID, message.Offset, err)
			}
			continue
		}

		if err := c.processor.ProcessTrackingEvent(ctx, event); err != nil {
			if isContextDone(ctx, err) {
				return nil
			}
			backoff = nextBackoff(backoff)
			log.Printf("process tracking event failed topic=%s group=%s event_id=%s err=%v backoff=%s", c.topic, c.groupID, event.EventID, err, backoff)
			if !sleepBackoff(ctx, backoff) {
				return nil
			}
			continue
		}
		backoff = 0

		if err := c.reader.CommitMessages(ctx, message); err != nil {
			if isContextDone(ctx, err) {
				return nil
			}
			log.Printf("commit tracking event failed topic=%s group=%s event_id=%s err=%v", c.topic, c.groupID, event.EventID, err)
			continue
		}
	}
}

func (c *TrackingConsumer) Close() error {
	return c.reader.Close()
}
