package middleware

import (
    "time"
    "github.com/gin-contrib/cors"
    "github.com/gin-gonic/gin"
)

// CORSMiddleware returns a Gin middleware with configurable allowed origins.
// Example: r.Use(middleware.CORSMiddleware([]string{"http://localhost:3000"}))
func CORSMiddleware(allowedOrigins []string) gin.HandlerFunc {
    cfg := cors.Config{
        AllowOrigins:     allowedOrigins,
        AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
        AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
        ExposeHeaders:    []string{"Content-Length", "Content-Type"},
        AllowCredentials: true,
        MaxAge:           12 * time.Hour,
    }
    return cors.New(cfg)
}