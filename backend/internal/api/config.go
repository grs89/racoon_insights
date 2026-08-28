package api

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"racoon/backend/internal/config"
	"racoon/backend/internal/poller"
)

func HandleGetConfig(c echo.Context) error {
	cfg := config.Get()
	return c.JSON(http.StatusOK, cfg)
}

func HandleUpdateConfig(c echo.Context) error {
	var payload config.AppConfig
	if err := c.Bind(&payload); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	cfg := config.Get()
	if payload.PollInterval > 0 {
		cfg.PollInterval = payload.PollInterval
	}
	if payload.RetentionDays > 0 {
		cfg.RetentionDays = payload.RetentionDays
	}
	if len(payload.Providers) > 0 {
		cfg.Providers = payload.Providers
	}
	cfg.SetupCompleted = true

	if err := config.Save(c.Request().Context(), cfg); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to update configuration: " + err.Error()})
	}

	poller.GlobalStore.Restart(c.Request().Context())

	return c.JSON(http.StatusOK, cfg)
}
