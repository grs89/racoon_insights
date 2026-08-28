package telemetry

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
)

func TestGenerateCorrelationID(t *testing.T) {
	id1 := GenerateCorrelationID()
	id2 := GenerateCorrelationID()

	if len(id1) < 16 {
		t.Errorf("expected correlation ID length >= 16, got: %d", len(id1))
	}
	if id1 == id2 {
		t.Errorf("correlation IDs should be unique: %s vs %s", id1, id2)
	}
}

func TestCorrelationMiddleware_InjectsHeader(t *testing.T) {
	e := echo.New()
	e.Use(CorrelationMiddleware())

	e.GET("/test", func(c echo.Context) error {
		corrID := GetCorrelationID(c.Request().Context())
		return c.String(http.StatusOK, corrID)
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got: %d", rec.Code)
	}

	corrHeader := rec.Header().Get("X-Correlation-ID")
	if corrHeader == "" {
		t.Error("expected X-Correlation-ID header in response")
	}

	resTimeHeader := rec.Header().Get("X-Response-Time-Ms")
	if resTimeHeader == "" {
		t.Error("expected X-Response-Time-Ms header in response")
	}

	body := strings.TrimSpace(rec.Body.String())
	if body != corrHeader {
		t.Errorf("context correlation ID %q does not match header %q", body, corrHeader)
	}
}

func TestCorrelationMiddleware_PropagatesExistingHeader(t *testing.T) {
	e := echo.New()
	e.Use(CorrelationMiddleware())

	e.GET("/test", func(c echo.Context) error {
		return c.NoContent(http.StatusOK)
	})

	customID := "client-trace-12345"
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("X-Correlation-ID", customID)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Header().Get("X-Correlation-ID") != customID {
		t.Errorf("expected propagated X-Correlation-ID %q, got: %q", customID, rec.Header().Get("X-Correlation-ID"))
	}
}
