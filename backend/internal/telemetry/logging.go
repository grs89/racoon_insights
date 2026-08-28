package telemetry

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/labstack/echo/v4"
)

type correlationIDKey struct{}

var Logger *slog.Logger

func init() {
	// Initialize default JSON structured logger (compatible with Datadog, ELK, CloudWatch, Loki)
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})
	Logger = slog.New(handler)
	slog.SetDefault(Logger)
}

// GenerateCorrelationID creates a unique 16-byte random hex string
func GenerateCorrelationID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("req-%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b)
}

// CorrelationMiddleware intercepts incoming HTTP requests, assigns/propagates X-Correlation-ID,
// inyects response headers X-Correlation-ID and X-Response-Time-Ms, and logs structured JSON.
func CorrelationMiddleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			start := time.Now()

			// Check if client supplied an X-Correlation-ID or X-Request-ID
			req := c.Request()
			corrID := req.Header.Get("X-Correlation-ID")
			if corrID == "" {
				corrID = req.Header.Get("X-Request-ID")
			}
			if corrID == "" {
				corrID = GenerateCorrelationID()
			}

			// Store in request context
			ctx := context.WithValue(req.Context(), correlationIDKey{}, corrID)
			c.SetRequest(req.WithContext(ctx))

			// Inject in response headers
			res := c.Response()
			res.Header().Set("X-Correlation-ID", corrID)

			// Process next handler
			err := next(c)
			if err != nil {
				c.Error(err)
			}

			duration := time.Since(start)
			res.Header().Set("X-Response-Time-Ms", fmt.Sprintf("%.2f", float64(duration.Microseconds())/1000.0))

			// Emit structured JSON log for request
			status := res.Status
			uri := req.URL.RequestURI()

			// Skip healthcheck noise from logs if 200 OK
			if strings.HasPrefix(uri, "/health") && status == http.StatusOK {
				return err
			}

			level := slog.LevelInfo
			if status >= 500 {
				level = slog.LevelError
			} else if status >= 400 {
				level = slog.LevelWarn
			}

			Logger.LogAttrs(
				ctx,
				level,
				"HTTP Request",
				slog.String("correlation_id", corrID),
				slog.String("method", req.Method),
				slog.String("uri", uri),
				slog.Int("status", status),
				slog.Float64("latency_ms", float64(duration.Microseconds())/1000.0),
				slog.String("ip", c.RealIP()),
				slog.String("user_agent", req.UserAgent()),
			)

			return err
		}
	}
}

// GetCorrelationID extracts the correlation ID from context
func GetCorrelationID(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if val, ok := ctx.Value(correlationIDKey{}).(string); ok {
		return val
	}
	return ""
}
