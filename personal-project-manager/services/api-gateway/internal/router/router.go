package router

import (
	"services/api-gateway/internal/middleware"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/sony/gobreaker"
	"golang.org/x/time/rate"
)

func SetupRouter(
	logger *logrus.Logger,
	jwtManager *middleware.JWTManager,
	cb *gobreaker.CircuitBreaker,
	rateLimit rate.Limit,
	burst int,
) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.Logger(logger))
	r.Use(middleware.CORSMiddleware([]string{"*"}))
	r.Use(middleware.CircuitBreakerMiddleware(cb))
	r.Use(middleware.RateLimitMiddleware(rateLimit, burst))

	api := r.Group("/api")
	{
		api.GET("/health", func(c *gin.Context) {
			c.JSON(200, gin.H{"status": "OK"})
		})
		api.GET("/public", func(c *gin.Context) {
			c.JSON(200, gin.H{"msg": "This is a public endpoint"})
		})

		protected := api.Group("/protected")
		protected.Use(middleware.JWTMiddleware(jwtManager))
		{
			protected.GET("/profile", func(c *gin.Context) {
				email := c.GetString("email")
				c.JSON(200, gin.H{"msg": "Hello " + email})
			})
			protected.GET("/downstream", func(c *gin.Context) {
				c.JSON(200, gin.H{"msg": "Called downstream service successfully"})
			})
		}
	}
	return r
}
