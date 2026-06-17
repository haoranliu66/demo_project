package main

import (
	"context"
	"log"
	"os/signal"
	"strings"
	"sync"
	"syscall"

	"photo-community-backend/internal/cache"
	"photo-community-backend/internal/config"
	kafkaadapter "photo-community-backend/internal/kafka"
	"photo-community-backend/internal/repository"
	"photo-community-backend/internal/service"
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
	redisClient, err := cache.NewRedis(cfg.Redis)
	if err != nil {
		log.Printf("initialize redis: %v; continuing without redis cache invalidation", err)
	}
	if redisClient != nil {
		defer redisClient.Close()
	}
	cacheStore := cache.NewStore(redisClient)

	economyProducer := kafkaadapter.NewEconomyProducer(cfg.Kafka)
	defer economyProducer.Close()
	economyConsumer := kafkaadapter.NewEconomyConsumer(cfg.Kafka, repository.NewEconomyRepository(db, cacheStore))
	defer economyConsumer.Close()
	trackingService := service.NewTrackingService(nil, economyProducer)
	trackingConsumer := kafkaadapter.NewTrackingConsumer(cfg.Kafka, trackingService)
	defer trackingConsumer.Close()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	log.Printf(
		"economy worker started kafka_brokers=%s topic=%s group_id=%s",
		strings.Join(cfg.Kafka.Brokers, ","),
		kafkaadapter.EconomyEventsTopic,
		kafkaadapter.EconomyConsumerGroupID,
	)
	log.Printf(
		"tracking worker started kafka_brokers=%s topic=%s group_id=%s",
		strings.Join(cfg.Kafka.Brokers, ","),
		kafkaadapter.TrackingEventsTopic,
		kafkaadapter.TrackingConsumerGroupID,
	)

	errCh := make(chan error, 2)
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		errCh <- economyConsumer.Run(ctx)
	}()
	go func() {
		defer wg.Done()
		errCh <- trackingConsumer.Run(ctx)
	}()

	go func() {
		for err := range errCh {
			if err != nil {
				log.Printf("consumer returned error; worker keeps running until signal: %v", err)
			}
		}
	}()

	<-ctx.Done()
	stop()
	wg.Wait()
	close(errCh)
}
