package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"photo-community-backend/internal/config"
	"photo-community-backend/internal/domain/economy"

	kafkago "github.com/segmentio/kafka-go"
)

const EconomyEventsTopic = "economy_events"

type EconomyProducer interface {
	PublishEconomyEvent(ctx context.Context, event economy.EconomyEvent) error
	Close() error
}

type economyProducer struct {
	writer  *kafkago.Writer
	brokers []string
	topic   string
}

func NewEconomyProducer(cfg config.KafkaConfig) EconomyProducer {
	return &economyProducer{
		writer: &kafkago.Writer{
			Addr:                   kafkago.TCP(cfg.Brokers...),
			Topic:                  EconomyEventsTopic,
			Balancer:               &kafkago.Hash{},
			RequiredAcks:           kafkago.RequireAll,
			WriteTimeout:           10 * time.Second,
			AllowAutoTopicCreation: true,
		},
		brokers: append([]string(nil), cfg.Brokers...),
		topic:   EconomyEventsTopic,
	}
}

func (p *economyProducer) PublishEconomyEvent(ctx context.Context, event economy.EconomyEvent) error {
	value, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshal economy event: %w", err)
	}

	message := kafkago.Message{Key: []byte(event.EventID), Value: value}
	for attempt := 1; attempt <= producerMaxAttempts; attempt++ {
		err = p.writer.WriteMessages(ctx, message)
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

	log.Printf(
		"economy publish failed trace_id=%s brokers=%s topic=%s event_id=%s err=%v",
		event.TraceID,
		strings.Join(p.brokers, ","),
		p.topic,
		event.EventID,
		err,
	)
	return fmt.Errorf("publish economy event: %w", err)
}

func (p *economyProducer) Close() error {
	return p.writer.Close()
}
