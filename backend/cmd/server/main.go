package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"racoon/backend/internal/api"
	"racoon/backend/internal/config"
	"racoon/backend/internal/db"
	"racoon/backend/internal/poller"
	"racoon/backend/internal/telemetry"
)

func main() {
	telemetry.Logger.Info("🦝 Starting Racoon Cloud Health Monitor Backend...")

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://racoon:racoon_secret@localhost:5432/racoon?sslmode=disable"
	}

	// Connect to Database and run migrations
	_, err := db.Connect(dbURL)
	if err != nil {
		telemetry.Logger.Warn("Could not connect to PostgreSQL. Operating with fallback memory store.", slog.String("error", err.Error()))
	}

	ctx := context.Background()

	// Load configuration from database
	_, err = config.Load(ctx)
	if err != nil {
		telemetry.Logger.Warn("Could not load configuration from DB.", slog.String("error", err.Error()))
	}

	// Start Polling engine
	poller.GlobalStore.Start(ctx)

	// Start Background Legal Retention Purge Worker
	poller.StartRetentionWorker(ctx)

	// Create Echo router
	router := api.NewRouter()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	server := &http.Server{
		Addr:         ":" + port,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
	}

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	go func() {
		telemetry.Logger.Info("HTTP Server started", slog.String("addr", "http://0.0.0.0:"+port))
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			telemetry.Logger.Error("Fatal server error", slog.String("error", err.Error()))
			os.Exit(1)
		}
	}()

	<-quit
	telemetry.Logger.Info("Shutting down server gracefully...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		telemetry.Logger.Error("Forced shutdown error", slog.String("error", err.Error()))
		os.Exit(1)
	}

	if db.Pool != nil {
		db.Pool.Close()
	}

	telemetry.Logger.Info("Server exited cleanly.")
}
