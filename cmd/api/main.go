package main

import (
	"log"

	"github.com/vaidusdp/chronos/internal/config"
)

func main() {
	if err := config.LoadEnv(); err != nil {
		log.Fatal("Failed to load .env: ", err)
	}

	databaseURL := config.GetEnv("DATABASE_URL")

	if databaseURL == "" {
		log.Fatal("DATABASE_URL is missing")
	}

	log.Println("Environment configuration loaded successfully")
}
