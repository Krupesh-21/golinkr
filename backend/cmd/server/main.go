package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Krupesh-21/golinkr/internal/db"
	"github.com/Krupesh-21/golinkr/pkg/middleware"
	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"golang.org/x/time/rate"
)

func main() {
	port := ":8080"

	if p := os.Getenv("PORT"); p != "" {
		port = ":" + p
	}

	if _, err := db.Get(); err !=nil{
		log.Fatalf("Failed to initialize db: %v",err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.InitSchema(ctx); err !=nil{
		log.Fatalf("Failed to init schema: %v",err)
	}

	router := chi.NewRouter()
	limiter := middleware.NewIPRateLimiter(rate.Every(time.Minute / 10),3)
	router.Use(middleware.RateLimit(limiter))
	router.Use(chimw.Logger)
	router.Use(chimw.Recoverer)
	router.Use(chimw.Heartbeat("/ping")) // health check

	router.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		_,err := db.Get()
		if err !=nil{
			http.Error(w, "Database unavailable", http.StatusServiceUnavailable)
			return
		}

		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	router.Get("/hello", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello from GoLinkr!"))
	})

	server := &http.Server{
		Addr:         port,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  30 * time.Second,
	}

	// starting server in go routine so that we can handle shutdown
	go func() {
		log.Printf("Starting server on %s", port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	// graceful shutdown on CTRL+C or SIGTERM
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting server down...")

	
	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced shutdown: %v", err)
	}
	log.Println("Server stopped gracefully")
}
