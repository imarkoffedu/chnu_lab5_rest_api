package main

import (
	"log"
	"net/http"
	"os"
	"sync"
)

var (
	logWriter *log.Logger
	logOnce   sync.Once
)

func initLogger() {
	logOnce.Do(func() {
		f, err := os.OpenFile("server.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			log.Printf("failed to open server.log: %v", err)
			return
		}
		logWriter = log.New(f, "", log.LstdFlags)
	})
}

func LoggingMiddleware(next http.Handler) http.Handler {
	initLogger()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if logWriter != nil {
			logWriter.Printf("%s %s", r.Method, r.URL.Path)
		}
		next.ServeHTTP(w, r)
	})
}

func AuthMiddleware(apiKey string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if apiKey == "" {
				// no auth required
				next.ServeHTTP(w, r)
				return
			}
			got := r.Header.Get("X-API-Key")
			if got == "" || got != apiKey {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte(`{"error":"unauthorized"}`))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
