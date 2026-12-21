package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/vaidusdp/chronos/internal/config"
	"github.com/vaidusdp/chronos/internal/database"
	"github.com/vaidusdp/chronos/internal/organisations"
	"github.com/vaidusdp/chronos/internal/router"
	"github.com/vaidusdp/chronos/internal/users"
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

	organisationRepo, err := organisations.NewRepository(pool)
	if err != nil {
		return fmt.Errorf("initialize organisation repository: %w", err)
	}

	organisationService, err := organisations.NewService(organisationRepo)
	if err != nil {
		return fmt.Errorf("initialize organisation service: %w", err)
	}

	organisationHandler, err := organisations.NewHandler(organisationService)
	if err != nil {
		return fmt.Errorf("initialize organisation handler: %w", err)
	}

	jwtSecret := config.GetEnv("JWT_SECRET")
	if jwtSecret == "" {
		return errors.New("JWT_SECRET is not configured")
	}

	userRepo, err := users.NewRepository(pool)
	if err != nil {
		return fmt.Errorf("initialize user repository: %w", err)
	}

	userService, err := users.NewService(userRepo)
	if err != nil {
		return fmt.Errorf("initialize user service: %w", err)
	}

	userHandler, err := users.NewHandler(userService, []byte(jwtSecret))
	if err != nil {
		return fmt.Errorf("initialize user handler: %w", err)
	}

	apiPort := config.GetEnv("API_PORT")
	if apiPort == "" {
		return errors.New("API_PORT is not configured")
	}
	mux := router.NewRouter(userHandler, organisationHandler, []byte(jwtSecret))

	server := &http.Server{
		Addr:              apiPort,
		Handler:           mux,
		ReadTimeout:       15 * time.Second,
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}

	shutdownCtx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	serverErr := make(chan error, 1)
	go func() {
		log.Printf("Chronos API running on %v", apiPort)
		serverErr <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("http server failed: %w", err)
		}

	case <-shutdownCtx.Done():
		log.Println("Shutdown signal received")
	}

	shutdownTimeoutCtx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	if err := server.Shutdown(shutdownTimeoutCtx); err != nil {
		if closeErr := server.Close(); closeErr != nil {
			return fmt.Errorf("shutdown failed: %w; forced close failed: %v", err, closeErr)
		}
		return fmt.Errorf("graceful shutdown failed: %w", err)
	}

	log.Println("Chronos API stopped gracefully")
	return nil
}
