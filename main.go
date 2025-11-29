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
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/users/", handleUsers)
	mux.HandleFunc("/users", handleUsers)
	mux.HandleFunc("/tests/", handleTests)
	mux.HandleFunc("/tests", handleTests)
	mux.HandleFunc("/assigned/", handleAssigned)
	mux.HandleFunc("/assigned", handleAssigned)

	apiKey := os.Getenv("API_KEY")
	if apiKey == "" {
		apiKey = "secret"
	}

	// Wrap mux with middlewares: auth then logging (logging outer to capture auth failures as well)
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

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit
	log.Println("shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("server shutdown failed: %v", err)
	}
	log.Println("server stopped")
}
