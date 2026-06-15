package main

import (
	"log"

	"photo-community-backend/internal/config"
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
	log.Print("migrations are up to date")
}
