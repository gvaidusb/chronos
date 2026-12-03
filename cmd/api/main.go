package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/vaidusdp/chronos/internal/config"
	"github.com/vaidusdp/chronos/internal/database"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	if err := config.LoadEnv(); err != nil {
		return fmt.Errorf("load env: %w", err)
	}

	databaseURL := config.GetEnv("DATABASE_URL")
	if databaseURL == "" {
		return errors.New("DATABASE_URL is not configured")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := database.NewPostgresPool(ctx, databaseURL)
	if err != nil {
		return fmt.Errorf("initialize Database : %w", err)
	}
	defer pool.Close()

	log.Println("Connected to PostgreSQL successfully")
	return nil
}
