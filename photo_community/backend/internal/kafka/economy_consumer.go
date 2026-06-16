package kafka

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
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
}

func NewEconomyConsumer(cfg config.KafkaConfig, processor EconomyEventProcessor) *EconomyConsumer {
	return &EconomyConsumer{
		reader: kafkago.NewReader(kafkago.ReaderConfig{
			Brokers: cfg.Brokers, Topic: EconomyEventsTopic,
			GroupID: EconomyConsumerGroupID, MinBytes: 1, MaxBytes: 10e6,
			MaxWait: time.Second, StartOffset: kafkago.FirstOffset,
		}),
		processor: processor,
	}
}

func (c *EconomyConsumer) Run(ctx context.Context) error {
	for {
		message, err := c.reader.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return fmt.Errorf("fetch economy event: %w", err)
		}
		var event economy.EconomyEvent
		if err := json.Unmarshal(message.Value, &event); err != nil {
			log.Printf("discard malformed economy event at offset %d: %v", message.Offset, err)
			if err := c.reader.CommitMessages(ctx, message); err != nil {
				return fmt.Errorf("commit malformed economy event: %w", err)
			}
			continue
		}
		for {
			err := c.processor.ProcessLedgerEvent(ctx, event)
			if err == nil {
				break
			}
			if errors.Is(err, economy.ErrInsufficientBalance) || errors.Is(err, economy.ErrInvalidEvent) {
				log.Printf("discard economy event %s: %v", event.EventID, err)
				break
			}
			log.Printf("retry economy event %s after error: %v", event.EventID, err)
			select {
			case <-ctx.Done():
				return nil
			case <-time.After(time.Second):
			}
		}
		if err := c.reader.CommitMessages(ctx, message); err != nil {
			return fmt.Errorf("commit economy event %s: %w", event.EventID, err)
		}
	}
}

func (c *EconomyConsumer) Close() error {
	return c.reader.Close()
}
