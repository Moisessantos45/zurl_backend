package middleware

import (
	"log/slog"
	"os"
	"time"

	"github.com/gin-gonic/gin"
)

func StructuredLogger(isProd bool) gin.HandlerFunc {
	var handler slog.Handler
	if isProd {
		handler = slog.NewJSONHandler(os.Stdout, nil)
	} else {
		handler = slog.NewTextHandler(os.Stdout, nil)
	}
	logger := slog.New(handler)

	return func(c *gin.Context) {
		start := time.Now()
		c.Next()

		latency := time.Since(start)
		status := c.Writer.Status()

		if isProd && status < 400 && latency <= 200*time.Millisecond {
			return
		}

		level := slog.LevelInfo
		if status >= 500 {
			level = slog.LevelError
		} else if status >= 400 || latency > 200*time.Millisecond {
			level = slog.LevelWarn
		}

		logger.Log(c.Request.Context(), level, "http_request",
			slog.String("request_id", c.GetString("RequestID")),
			slog.String("method", c.Request.Method),
			slog.String("path", c.Request.URL.Path),
			slog.Int("status", status),
			slog.Int64("latency_ms", latency.Milliseconds()),
			slog.String("ip", c.ClientIP()),
		)
	}
}
