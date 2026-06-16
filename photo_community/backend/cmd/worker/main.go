package main

import (
	"context"
	"log"
	"os/signal"
	"strings"
	"syscall"

	"photo-community-backend/internal/config"
	kafkaadapter "photo-community-backend/internal/kafka"
	"photo-community-backend/internal/repository"
	"photo-community-backend/migrations"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}
	db, err := repository.NewMySQL(cfg.MySQL)
	if err != nil {
		log.Fatalf("initialize mysql: %v", err)
	}
	defer db.Close()
	if err := migrations.Up(db); err != nil {
		log.Fatalf("run migrations: %v", err)
	}

	consumer := kafkaadapter.NewEconomyConsumer(cfg.Kafka, repository.NewEconomyRepository(db))
	defer consumer.Close()
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	log.Printf(
		"economy worker started brokers=%s topic=%s group_id=%s",
		strings.Join(cfg.Kafka.Brokers, ","),
		kafkaadapter.EconomyEventsTopic,
		kafkaadapter.EconomyConsumerGroupID,
	)
	if err := consumer.Run(ctx); err != nil {
		log.Fatalf("run economy consumer: %v", err)
	}
}
