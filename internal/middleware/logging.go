package middleware

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/angelsinghal/logsense/internal/metrics"
	"github.com/angelsinghal/logsense/internal/platform/logctx"
)

func StructuredLogger(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.FullPath()
		if path == "" {
			path = c.Request.URL.Path
		}

		c.Next()

		status := c.Writer.Status()
		latency := time.Since(start)
		requestID := GetRequestID(c)

		metrics.HTTPRequestsTotal.Add(1)
		if status >= 500 {
			metrics.HTTP5xxTotal.Add(1)
		}
		metrics.IncLabeled("logsense_http_requests_labeled_total", map[string]string{
			"method": c.Request.Method,
			"route":  path,
			"status": formatStatusClass(status),
		})

		logctx.Logger(logger, c.Request.Context()).Info("http request",
			"method", c.Request.Method,
			"path", path,
			"status", status,
			"latency_ms", latency.Milliseconds(),
			"client_ip", c.ClientIP(),
			"bytes_out", c.Writer.Size(),
			"request_id", requestID,
		)
	}
}

func formatStatusClass(status int) string {
	switch {
	case status >= 500:
		return "5xx"
	case status >= 400:
		return "4xx"
	case status >= 300:
		return "3xx"
	case status >= 200:
		return "2xx"
	default:
		return "other"
	}
}
