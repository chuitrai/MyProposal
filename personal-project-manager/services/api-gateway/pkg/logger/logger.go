package logger

import (
	"os"
	"strings"

	"github.com/sirupsen/logrus"
)

// Default context fields for every log entry
var (
	serviceName = getEnv("SERVICE_NAME", "api-gateway")
	environment = getEnv("ENVIRONMENT", "development")
	version     = getEnv("SERVICE_VERSION", "unknown")
)

// getEnv returns the value of the environment variable or a default
func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// New returns a configured logrus.Logger instance
func New() *logrus.Logger {
	logger := logrus.New()

	// Set JSON formatter for structured logging (easy for ELK, Loki, Datadog)
	logger.SetFormatter(&logrus.JSONFormatter{})

	// Set log level from LOG_LEVEL env (default: info)
	levelStr := strings.ToLower(getEnv("LOG_LEVEL", "info"))
	level, err := logrus.ParseLevel(levelStr)
	if err != nil {
		level = logrus.InfoLevel
	}
	logger.SetLevel(level)

	// Add default context fields to every log entry via a hook
	logger.AddHook(&defaultFieldsHook{
		fields: logrus.Fields{
			"service": serviceName,
			"env":     environment,
			"version": version,
		},
	})

	// Optional: log to file if LOG_FILE is set, else stdout
	logFile := os.Getenv("LOG_FILE")
	if logFile != "" {
		f, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err == nil {
			logger.SetOutput(f)
		} else {
			// fallback to stdout if file can't be opened
			logger.SetOutput(os.Stdout)
			logger.WithError(err).Warn("Failed to open log file, using stdout")
		}
	} else {
		logger.SetOutput(os.Stdout)
	}

	return logger
}

// defaultFieldsHook injects default fields into every log entry
type defaultFieldsHook struct {
	fields logrus.Fields
}

func (h *defaultFieldsHook) Levels() []logrus.Level {
	return logrus.AllLevels
}

func (h *defaultFieldsHook) Fire(entry *logrus.Entry) error {
	for k, v := range h.fields {
		entry.Data[k] = v
	}
	return nil
}
