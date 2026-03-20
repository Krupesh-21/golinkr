package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Krupesh-21/golinkr/config"
	"github.com/Krupesh-21/golinkr/internal/auth"
	"github.com/Krupesh-21/golinkr/internal/db"
	"github.com/Krupesh-21/golinkr/pkg/middleware"
	"github.com/Krupesh-21/golinkr/pkg/shortener"
	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"golang.org/x/time/rate"
)

func main() {
	cfg, err := config.LoadConfig()
	 if err != nil {
        log.Fatal("config error:", err)
    }
	port := ""

	if p := cfg.Port; p != "" {
		port = ":" + p
	}

	if _, err := db.Get(); err != nil {
		log.Fatalf("Failed to initialize db: %v", err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.InitSchema(ctx); err != nil {
		log.Fatalf("Failed to init schema: %v", err)
	}

	svc, err := shortener.NewService()
	if err != nil {
		log.Fatalf("Failed to create shortener service: %v", err)
	}

	router := chi.NewRouter()

	jwtService, err := auth.NewJWTService()
	if err != nil{
		log.Fatal(err)
	}
	authHandlers := auth.NewAuthHandlers(jwtService)

	limiter := middleware.NewIPRateLimiter(rate.Every(time.Minute/10), 3)

	router.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{"http://localhost:3000", "http://localhost:5173"},
		AllowedMethods: []string{"GET","POST","PUT","DELETE","OPTIONS"},
		AllowedHeaders: []string{"Accept", "Authorization","Content-Type","X-CSRF-Token"},
		ExposedHeaders: []string{"Link"},
		AllowCredentials: false,
		MaxAge: 300,
	}))

	router.Use(chimw.Logger)
	router.Use(chimw.Recoverer)
	router.Use(middleware.RateLimit(limiter))
	router.Use(chimw.Heartbeat("/ping")) // health check

	router.Post("/api/auth/register", authHandlers.Register)
	router.Post("/api/auth/login", authHandlers.Login)
	router.Post("/api/auth/refresh", authHandlers.Refresh)

	router.Post("/api/auth/logout", jwtService.AuthMiddleware(authHandlers.Logout))
	router.Post("/api/shorten", jwtService.AuthMiddleware(svc.HandleShorten))
	router.Get("/api/stats/{code}", jwtService.AuthMiddleware(svc.HandleGetStats))
	router.Get("/api/links", jwtService.AuthMiddleware(svc.HandleGetAllLinks))

	router.Get("/{code}", svc.HandleRedirect)

	router.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		_, err := db.Get()
		if err != nil {
			http.Error(w, "Database unavailable", http.StatusServiceUnavailable)
			return
		}

		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	router.Get("/hello", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello from GoLinkr!"))
	})

	router.Get("/debug/expiry", func(w http.ResponseWriter, r *http.Request) {
    count, err := svc.DeleteExpired(r.Context())
    if err != nil {
        http.Error(w, fmt.Sprintf("Error: %v", err), 500)
        return
    }
    fmt.Fprintf(w, "Deleted %d expired links\n", count)
})

	// 	router.Get("/test-shorten", func(w http.ResponseWriter, r *http.Request) {
	// 	code, err := shortener.Shorten(r.Context(), "https://example.com", 30)
	// 	if err != nil {
	// 		http.Error(w, err.Error(), 500)
	// 		return
	// 	}
	// 	fmt.Fprintf(w, "Short code: %s\n", code)
	// })

	server := &http.Server{
		Addr:         port,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  30 * time.Second,
	}
	expiryCtx, expiryCancel := context.WithCancel(context.Background())

	go func ()  {
		ticker := time.NewTicker(5*time.Second)
		defer ticker.Stop()

		for{
			select{
			case <- expiryCtx.Done():
				log.Println("Expiry job shutting down")
			case <-ticker.C:
				if _, err := svc.DeleteExpired(expiryCtx); err !=nil{
					log.Printf("Expiry job error: %v",err)
				}
			}
		}
	}()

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

	expiryCancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced shutdown: %v", err)
	}

	finalCtx, finalCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer finalCancel()

	if _, err := svc.DeleteExpired(finalCtx);err !=nil{
		log.Printf("Final expiry run failed: %v",err)
	}
	log.Println("Server stopped gracefully")
}
