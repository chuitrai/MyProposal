package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"

	"services/user-service/internal/database"
	"services/user-service/internal/handler"
	"services/user-service/internal/repository"
	"services/user-service/internal/service"
)

func main() {
	// 1. Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	port := os.Getenv("USER_SERVICE_PORT")
	if port == "" {
		port = "8080"
	}

	// 2. Connect to database
	db, err := database.NewPostgresDB()
	if err != nil {
		log.Fatalf("Failed to connect to DB: %v", err)
	}
	defer db.Close()

	// 3. Run migrations (simple example, production should use a migration tool)
	// database.RunMigrations(db)

	// 4. Init repository, service, handler (chuẩn hóa DI)
	repo := repository.NewUserRepository(db)
	userService := service.NewUserService(repo)
	passwordService := service.NewPasswordService()
	authService := service.NewAuthService(os.Getenv("JWT_SECRET"), 24*time.Hour)

	userHandler := handler.NewUserHandler(userService, passwordService, authService)
	authHandler := handler.NewAuthHandler(authService, passwordService)

	// 5. Setup router & middleware
	r := mux.NewRouter()
	r.Use(loggingMiddleware)

	// User endpoints
	r.HandleFunc("/users/register", userHandler.RegisterHandler).Methods("POST")
	r.HandleFunc("/users/login", userHandler.LoginHandler).Methods("POST")
	r.HandleFunc("/users", userHandler.ListUsersHandler).Methods("GET")
	r.HandleFunc("/users/{id}", userHandler.GetUserHandler).Methods("GET")
	r.HandleFunc("/users/{id}", userHandler.UpdateProfileHandler).Methods("PUT")

	// Auth endpoints (email verify, 2FA, refresh token)
	r.HandleFunc("/auth/verify-email", authHandler.VerifyEmailHandler).Methods("POST")
	r.HandleFunc("/auth/2fa/setup", authHandler.TwoFactorSetupHandler).Methods("POST")
	r.HandleFunc("/auth/2fa/verify", authHandler.TwoFactorVerifyHandler).Methods("POST")
	r.HandleFunc("/auth/refresh", authHandler.RefreshTokenHandler).Methods("POST")

	r.HandleFunc("/health", healthHandler).Methods("GET")

	// 6. Start server
	log.Printf("User Service running on :%s", port)
	srv := &http.Server{
		Handler:      r,
		Addr:         ":" + port,
		WriteTimeout: 15 * time.Second,
		ReadTimeout:  15 * time.Second,
	}
	log.Fatal(srv.ListenAndServe())
}

// loggingMiddleware logs all requests in JSON format
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf(`{"method":"%s","path":"%s","duration_ms":%d}`,
			r.Method, r.URL.Path, time.Since(start).Milliseconds())
	})
}

// healthHandler for readiness/liveness probe
func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}
