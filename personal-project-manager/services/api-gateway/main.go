package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"services/api-gateway/internal/middleware"
	"services/api-gateway/internal/router"
	"services/api-gateway/pkg/logger"
	"syscall"
	"time"

	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/sony/gobreaker"
	"golang.org/x/time/rate"
)

// main is the entry point for the API Gateway service.
func main() {
	// Load .env file nếu có
	err := godotenv.Load(".env")
	if err != nil {
		log.Println("No .env file found, relying on environment variables")
	}

	// 1. Load configuration from environment variables
	cfg := struct {
		Server   struct{ Port string }
		JWT      struct{ Secret string }
		Timeout  int
		RedisURL string
	}{}

	cfg.Server.Port = os.Getenv("PORT")
	if cfg.Server.Port == "" {
		cfg.Server.Port = "8080"
	}

	cfg.JWT.Secret = os.Getenv("JWT_SECRET")
	if cfg.JWT.Secret == "" {
		log.Fatal("JWT_SECRET environment variable required")
	}

	cfg.RedisURL = os.Getenv("REDIS_URL")
	if cfg.RedisURL == "" {
		log.Fatal("REDIS_URL environment variable required")
	}

	cfg.Timeout = 5 // default timeout in seconds

	// 2. Initialize structured logger (JSON)
	appLogger := logger.New()
	gin.DefaultWriter = appLogger.Writer()
	gin.DefaultErrorWriter = appLogger.Writer()

	// 3. Initialize middleware dependencies
	jwtDuration := 24 * time.Hour
	if d := os.Getenv("JWT_DURATION_HOURS"); d != "" {
		if h, err := strconv.Atoi(d); err == nil {
			jwtDuration = time.Duration(h) * time.Hour
		}
	}
	jwtManager := middleware.NewJWTManager(cfg.JWT.Secret, jwtDuration)

	cb := gobreaker.NewCircuitBreaker(gobreaker.Settings{
		Name:        "api-gateway",
		MaxRequests: 5,
		Interval:    60 * time.Second,
		Timeout:     30 * time.Second,
		ReadyToTrip: func(counts gobreaker.Counts) bool {
			return counts.ConsecutiveFailures > 3
		},
	})

	rateLimitRequests := 100
	rateLimitDuration := time.Minute
	if v := os.Getenv("RATE_LIMIT_REQUESTS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			rateLimitRequests = n
		}
	}
	if v := os.Getenv("RATE_LIMIT_DURATION"); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			rateLimitDuration = d
		}
	}
	rateLimit := float64(rateLimitRequests) / rateLimitDuration.Seconds()
	burst := rateLimitRequests

	// 4. Setup router with all middleware
	r := router.SetupRouter(appLogger, jwtManager, cb, rate.Limit(rateLimit), burst)

	// 5. Start server with graceful shutdown
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%s", cfg.Server.Port),
		Handler: r,
	}

	// Listen for interrupt signals for graceful shutdown
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	}()
	log.Printf("API Gateway running on port %s", cfg.Server.Port)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}
	log.Println("Server exiting")
}
