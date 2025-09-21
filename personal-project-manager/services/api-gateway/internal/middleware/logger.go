package middleware

import (
    "time"
    "github.com/gin-gonic/gin"
    "github.com/sirupsen/logrus"
)

func Logger(logger *logrus.Logger) gin.HandlerFunc {
    return func(c *gin.Context) {
        start := time.Now()
        c.Next()
        latency := time.Since(start)
        entry := logger.WithFields(logrus.Fields{
            "status":     c.Writer.Status(),
            "method":     c.Request.Method,
            "path":       c.Request.URL.Path,
            "ip":         c.ClientIP(),
            "user-agent": c.Request.UserAgent(),
            "latency":    latency.String(),
        })
        if len(c.Errors) > 0 {
            entry.WithField("errors", c.Errors.String()).Error("request error")
        } else {
            entry.Info("request handled")
        }
    }
}