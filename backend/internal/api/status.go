package api

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"racoon/backend/internal/poller"
)

func HandleGetStatus(c echo.Context) error {
	data := poller.GlobalStore.GetAll()
	return c.JSON(http.StatusOK, data)
}

func HandleGetStatusByProvider(c echo.Context) error {
	provider := c.Param("provider")
	incs := poller.GlobalStore.GetByProvider(provider)
	return c.JSON(http.StatusOK, map[string]interface{}{
		"provider":  provider,
		"incidents": incs,
		"total":     len(incs),
	})
}
