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

	"github.com/joho/godotenv"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := godotenv.Load(); err != nil {
		log.Printf("godotenv: %v", err)
	}

	mux := http.NewServeMux()

	apiKey := os.Getenv("API_KEY")
	if apiKey == "" {
		log.Fatalf("API_KEY is not set")
	}

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatalf("DATABASE_URL is not set")
	}

	storage, err := NewStorage(ctx, dsn)
	if err != nil {
		log.Fatalf("failed to init storage: %v", err)
	}
	defer storage.Close()

	handlers := NewHandler(storage)
	mux.HandleFunc("/users/", handlers.Users)
	mux.HandleFunc("/users", handlers.Users)
	mux.HandleFunc("/tests/", handlers.Tests)
	mux.HandleFunc("/tests", handlers.Tests)
	mux.HandleFunc("/assigned/", handlers.Assigned)
	mux.HandleFunc("/assigned", handlers.Assigned)

	handler := LoggingMiddleware(AuthMiddleware(apiKey)(mux))

	srv := &http.Server{
		Addr:         ":8090",
		Handler:      handler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("starting server on %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server failed: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit
	log.Println("shutting down server...")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("server shutdown failed: %v", err)
	}
	log.Println("server stopped")
}
