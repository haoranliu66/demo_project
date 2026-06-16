package kafka

import (
	"context"
	"encoding/json"
	"fmt"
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
	writer *kafkago.Writer
}

func NewEconomyProducer(cfg config.KafkaConfig) EconomyProducer {
	return &economyProducer{writer: &kafkago.Writer{
		Addr:                   kafkago.TCP(cfg.Brokers...),
		Topic:                  EconomyEventsTopic,
		Balancer:               &kafkago.Hash{},
		RequiredAcks:           kafkago.RequireAll,
		WriteTimeout:           10 * time.Second,
		AllowAutoTopicCreation: true,
	}}
}

func (p *economyProducer) PublishEconomyEvent(ctx context.Context, event economy.EconomyEvent) error {
	value, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshal economy event: %w", err)
	}
	if err := p.writer.WriteMessages(ctx, kafkago.Message{Key: []byte(event.EventID), Value: value}); err != nil {
		return fmt.Errorf("publish economy event: %w", err)
	}
	return nil
}

func (p *economyProducer) Close() error {
	return p.writer.Close()
}
