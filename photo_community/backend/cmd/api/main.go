package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"photo-community-backend/internal/cache"
	"photo-community-backend/internal/config"
	domainabac "photo-community-backend/internal/domain/abac"
	"photo-community-backend/internal/handler"
	kafkaadapter "photo-community-backend/internal/kafka"
	"photo-community-backend/internal/repository"
	"photo-community-backend/internal/server"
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
		log.Fatalf("initialize redis: %v", err)
	}
	defer redisClient.Close()

	userRepository := repository.NewUserRepository(db)
	authService, err := service.NewAuthService(userRepository, cfg.JWTSecret)
	if err != nil {
		log.Fatalf("initialize auth service: %v", err)
	}
	authHandler := handler.NewAuthHandler(authService)
	postRepository := repository.NewPostRepository(db)
	postService := service.NewPostService(postRepository)
	abacService := service.NewABACService(
		domainabac.NewEngine(),
		repository.NewUserAttributeRepository(db),
		postRepository,
		repository.NewResourceAllowlistRepository(db),
	)
	economyProducer := kafkaadapter.NewEconomyProducer(cfg.Kafka)
	defer economyProducer.Close()
	economyService := service.NewEconomyService(economyProducer, repository.NewUserAttributeRepository(db))
	postHandler := handler.NewPostHandlerWithEconomy(postService, abacService, economyService)
	trackingProducer := kafkaadapter.NewTrackingProducer(cfg.Kafka)
	defer trackingProducer.Close()
	trackingService := service.NewTrackingService(trackingProducer, economyProducer)
	trackingHandler := handler.NewTrackingHandler(trackingService)

	httpServer := &http.Server{
		Addr: cfg.HTTPAddr,
		Handler: server.NewRouter(
			server.WithAuth(authHandler, cfg.JWTSecret),
			server.WithPosts(postHandler, cfg.JWTSecret),
			server.WithTracking(trackingHandler, cfg.JWTSecret),
			server.WithRedis(redisClient),
		),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("API listening on %s", cfg.HTTPAddr)
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("serve HTTP: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(ctx); err != nil {
		log.Printf("shutdown HTTP server: %v", err)
	}
}
