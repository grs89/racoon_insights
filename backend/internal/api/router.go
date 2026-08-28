package api

import (
	"context"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"racoon/backend/internal/db"
	"racoon/backend/internal/poller"
	"racoon/backend/internal/telemetry"
)

func healthHandler(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]interface{}{
		"status":    "ok",
		"service":   "racoon-backend",
		"timestamp": time.Now().Format(time.RFC3339),
	})
}

func deepHealthHandler(c echo.Context) error {
	ctx, cancel := context.WithTimeout(c.Request().Context(), 3*time.Second)
	defer cancel()

	dbStart := time.Now()
	var dbErr error
	var dbLatencyMs float64

	if db.Pool == nil {
		dbErr = echo.NewHTTPError(http.StatusServiceUnavailable, "database pool not initialized")
	} else {
		var one int
		err := db.Pool.QueryRow(ctx, "SELECT 1").Scan(&one)
		dbLatencyMs = float64(time.Since(dbStart).Microseconds()) / 1000.0
		if err != nil {
			dbErr = err
		}
	}

	pollerSummary := poller.GlobalStore.GetAll()
	lastFetched, _ := pollerSummary["last_fetched"].(string)

	isHealthy := dbErr == nil
	statusCode := http.StatusOK
	statusText := "healthy"

	if !isHealthy {
		statusCode = http.StatusServiceUnavailable
		statusText = "degraded"
	}

	return c.JSON(statusCode, map[string]interface{}{
		"status":    statusText,
		"timestamp": time.Now().Format(time.RFC3339),
		"checks": map[string]interface{}{
			"database": map[string]interface{}{
				"status":     func() string { if dbErr == nil { return "up" }; return "down" }(),
				"latency_ms": dbLatencyMs,
				"error":      func() string { if dbErr != nil { return dbErr.Error() }; return "" }(),
			},
			"poller": map[string]interface{}{
				"status":       "up",
				"last_fetched": lastFetched,
			},
		},
	})
}

func NewRouter() *echo.Echo {
	e := echo.New()
	e.HideBanner = true

	// Enterprise Telemetry Middleware (Correlation-ID injection & Structured JSON access logging)
	e.Use(telemetry.CorrelationMiddleware())
	e.Use(middleware.Recover())
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{http.MethodGet, http.MethodHead, http.MethodPut, http.MethodPatch, http.MethodPost, http.MethodDelete},
		AllowHeaders: []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept, echo.HeaderAuthorization, "X-Correlation-ID", "X-Request-ID"},
		ExposeHeaders: []string{"X-Correlation-ID", "X-Response-Time-Ms"},
	}))

	// Root health probes
	e.GET("/health", healthHandler)
	e.GET("/health/deep", deepHealthHandler)

	apiGroup := e.Group("/api")

	// API health probes (allows /api/v1/health & /api/v1/health/deep via Gateway)
	apiGroup.GET("/health", healthHandler)
	apiGroup.GET("/health/deep", deepHealthHandler)

	// Setup endpoints
	apiGroup.GET("/setup/status", HandleSetupStatus)
	apiGroup.POST("/setup/complete", HandleSetupComplete)

	// Status endpoints
	apiGroup.GET("/status", HandleGetStatus)
	apiGroup.GET("/status/:provider", HandleGetStatusByProvider)

	// History & Timeline
	apiGroup.GET("/history", HandleGetHistory)
	apiGroup.GET("/history/timeline", HandleGetTimeline)

	// Config
	apiGroup.GET("/config", HandleGetConfig)
	apiGroup.PUT("/config", HandleUpdateConfig)

	// Alerts
	apiGroup.GET("/alerts/channels", HandleListChannels)
	apiGroup.POST("/alerts/channels", HandleCreateChannel)
	apiGroup.DELETE("/alerts/channels/:id", HandleDeleteChannel)
	apiGroup.POST("/alerts/channels/test", HandleTestChannel)

	apiGroup.GET("/alerts/rules", HandleListRules)
	apiGroup.POST("/alerts/rules", HandleCreateRule)
	apiGroup.DELETE("/alerts/rules/:id", HandleDeleteRule)

	apiGroup.GET("/alerts/history", HandleListAlertHistory)

	return e
}
