package main

import (
	"flight-booking/internal/config"
	"flight-booking/internal/db"
	"flight-booking/internal/opensearch"
	"flight-booking/internal/routes"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	dbConn, err := db.NewPostgres(cfg.PostgresURL)
	if err != nil {
		log.Fatalf("Failed to connect to Postgres: %v", err)
	}
	defer dbConn.Close()

	osClient, err := opensearch.NewClient(cfg.OpensearchURL)
	if err != nil {
		log.Fatalf("Failed to connect to OpenSearch: %v", err)
	}

	redisClient, err := db.NewRedis(cfg.RedisURL)
	if err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}
	defer redisClient.Close()

	r := chi.NewRouter()
	routes.SetupRoutes(r, dbConn, osClient, redisClient, cfg.JWTSecret)

	log.Println("Server starting on :8080")
	if err := http.ListenAndServe(":8080", r); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
