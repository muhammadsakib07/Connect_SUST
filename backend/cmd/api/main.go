package main

import (
	"errors"
	"log"
	"net/http"
	"time"

	"project250/backend/internal/config"
	"project250/backend/internal/database"
	"project250/backend/internal/routes"
)

func main() {
	cfg := config.Load()

	if len(cfg.JWTSecret) < 32 {
		log.Fatal("JWT_SECRET must be at least 32 characters")
	}

	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Could not connect to PostgreSQL: %v", err)
	}
	defer db.Close()

	log.Println("PostgreSQL connected successfully")

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           routes.New(db, cfg.JWTSecret),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("ConnectSUST API starting on http://localhost:%s", cfg.Port)

	err = server.ListenAndServe()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("server failed: %v", err)
	}
}
