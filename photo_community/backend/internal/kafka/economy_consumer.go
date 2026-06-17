package kafka

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"time"

	"photo-community-backend/internal/config"
	"photo-community-backend/internal/domain/economy"

	kafkago "github.com/segmentio/kafka-go"
)

const EconomyConsumerGroupID = "photo-economy-consumer"

type EconomyEventProcessor interface {
	ProcessLedgerEvent(ctx context.Context, event economy.EconomyEvent) error
}

type EconomyConsumer struct {
	reader    *kafkago.Reader
	processor EconomyEventProcessor
	topic     string
	groupID   string
}

func NewEconomyConsumer(cfg config.KafkaConfig, processor EconomyEventProcessor) *EconomyConsumer {
	return &EconomyConsumer{
		reader: kafkago.NewReader(kafkago.ReaderConfig{
			Brokers: cfg.Brokers, Topic: EconomyEventsTopic,
			GroupID: EconomyConsumerGroupID, MinBytes: 1, MaxBytes: 10e6,
			MaxWait: time.Second, StartOffset: kafkago.FirstOffset,
		}),
		processor: processor,
		topic:     EconomyEventsTopic,
		groupID:   EconomyConsumerGroupID,
	}
}

func (c *EconomyConsumer) Run(ctx context.Context) error {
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

		var event economy.EconomyEvent
		if err := json.Unmarshal(message.Value, &event); err != nil {
			log.Printf("discard malformed economy event topic=%s group=%s offset=%d err=%v", c.topic, c.groupID, message.Offset, err)
			if err := c.reader.CommitMessages(ctx, message); err != nil {
				log.Printf("commit malformed economy event failed topic=%s group=%s offset=%d err=%v", c.topic, c.groupID, message.Offset, err)
			}
			continue
		}

		if err := c.processor.ProcessLedgerEvent(ctx, event); err != nil {
			if isContextDone(ctx, err) {
				return nil
			}
			if errors.Is(err, economy.ErrInsufficientBalance) || errors.Is(err, economy.ErrInvalidEvent) {
				log.Printf("discard economy event topic=%s group=%s event_id=%s err=%v", c.topic, c.groupID, event.EventID, err)
				if err := c.reader.CommitMessages(ctx, message); err != nil {
					log.Printf("commit discarded economy event failed topic=%s group=%s event_id=%s err=%v", c.topic, c.groupID, event.EventID, err)
				}
				continue
			}
			backoff = nextBackoff(backoff)
			log.Printf("process economy event failed topic=%s group=%s event_id=%s err=%v backoff=%s", c.topic, c.groupID, event.EventID, err, backoff)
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
			log.Printf("commit economy event failed topic=%s group=%s event_id=%s err=%v", c.topic, c.groupID, event.EventID, err)
			continue
		}
	}
}

func (c *EconomyConsumer) Close() error {
	return c.reader.Close()
}
