package main

import (
	"log"
	"strings"

	"photo-community-backend/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	log.Printf("Kafka brokers: %s", strings.Join(cfg.Kafka.Brokers, ","))
}
