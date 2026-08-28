package alerts

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"racoon/backend/internal/scraper"
	"racoon/backend/internal/security"
)

// ─────────────────────────────────────────────────────────────────────────────
// Test helpers
// ─────────────────────────────────────────────────────────────────────────────

func sampleIncident() scraper.Incident {
	return scraper.Incident{
		ID:          "aws-test-001",
		Provider:    "aws",
		Service:     "Amazon EC2",
		Region:      "us-east-1",
		Title:       "EC2 connectivity issue",
		Description: "Customers in us-east-1 may experience packet loss.",
		Status:      "investigating",
		Severity:    "critical",
		Lat:         37.9268,
		Lon:         -78.0249,
		StartedAt:   time.Now().Add(-30 * time.Minute),
		SourceURL:   "https://status.aws.amazon.com/",
	}
}

func channelWithURL(t, url string) Channel {
	return Channel{
		ID:      "ch-test-001",
		Name:    "Test Channel",
		Type:    t,
		Config:  map[string]interface{}{"url": url},
		Enabled: true,
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// SendAlert routing
// ─────────────────────────────────────────────────────────────────────────────

func TestSendAlert_UnsupportedType(t *testing.T) {
	ch := Channel{Type: "discord"}
	inc := sampleIncident()
	err := SendAlert(context.Background(), ch, inc)
	if err == nil {
		t.Error("expected error for unsupported channel type, got nil")
	}
	if !strings.Contains(err.Error(), "unsupported") {
		t.Errorf("error should mention 'unsupported', got: %v", err)
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// Slack webhook
// ─────────────────────────────────────────────────────────────────────────────

func TestSendAlert_Slack_Success(t *testing.T) {
	var received map[string]interface{}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &received)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	ch := channelWithURL("slack", srv.URL)
	inc := sampleIncident()

	ctx := security.WithBypassSSRF(context.Background())
	err := SendAlert(ctx, ch, inc)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if received == nil {
		t.Fatal("no payload received by mock server")
	}
	text, _ := received["text"].(string)
	if !strings.Contains(text, "AWS") {
		t.Errorf("slack text should contain provider name, got: %q", text)
	}
	if !strings.Contains(text, "CRITICAL") {
		t.Errorf("slack text should contain severity, got: %q", text)
	}
}

func TestSendAlert_Slack_NoURL(t *testing.T) {
	ch := Channel{Type: "slack", Config: map[string]interface{}{}}
	inc := sampleIncident()
	err := SendAlert(context.Background(), ch, inc)
	if err == nil {
		t.Error("expected error for missing slack url, got nil")
	}
}

func TestSendAlert_Slack_ServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	ch := channelWithURL("slack", srv.URL)
	inc := sampleIncident()
	ctx := security.WithBypassSSRF(context.Background())
	err := SendAlert(ctx, ch, inc)
	if err == nil {
		t.Error("expected error for 500 response, got nil")
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// Microsoft Teams webhook
// ─────────────────────────────────────────────────────────────────────────────

func TestSendAlert_Teams_Success(t *testing.T) {
	var received map[string]interface{}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &received)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	ch := channelWithURL("teams", srv.URL)
	inc := sampleIncident()

	ctx := security.WithBypassSSRF(context.Background())
	err := SendAlert(ctx, ch, inc)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	msgType, _ := received["@type"].(string)
	if msgType != "MessageCard" {
		t.Errorf("expected MessageCard @type, got: %q", msgType)
	}
}

func TestSendAlert_Teams_NoURL(t *testing.T) {
	ch := Channel{Type: "teams", Config: map[string]interface{}{}}
	err := SendAlert(context.Background(), ch, sampleIncident())
	if err == nil {
		t.Error("expected error for missing teams webhook url")
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// Generic Webhook
// ─────────────────────────────────────────────────────────────────────────────

func TestSendAlert_Webhook_Success(t *testing.T) {
	var received CloudEvent

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &received)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	ch := channelWithURL("webhook", srv.URL)
	inc := sampleIncident()

	ctx := security.WithBypassSSRF(context.Background())
	err := SendAlert(ctx, ch, inc)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if received.SpecVersion != "1.0" {
		t.Errorf("specversion: got %q, want %q", received.SpecVersion, "1.0")
	}
}

func TestSendAlert_Webhook_NoURL(t *testing.T) {
	ch := Channel{Type: "webhook", Config: map[string]interface{}{}}
	err := SendAlert(context.Background(), ch, sampleIncident())
	if err == nil {
		t.Error("expected error for missing webhook url")
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// Email — config validation
// ─────────────────────────────────────────────────────────────────────────────

func TestSendAlert_Email_MissingConfig(t *testing.T) {
	ch := Channel{Type: "email", Config: map[string]interface{}{}}
	err := SendAlert(context.Background(), ch, sampleIncident())
	if err == nil {
		t.Error("expected error for missing smtp_host/to, got nil")
	}
	if !strings.Contains(err.Error(), "smtp_host") && !strings.Contains(err.Error(), "required") {
		t.Errorf("error should mention config requirements, got: %v", err)
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// postJSON helper
// ─────────────────────────────────────────────────────────────────────────────

func TestPostJSON_ValidPayload(t *testing.T) {
	var received map[string]interface{}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &received)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	payload := map[string]interface{}{"hello": "world", "count": 42}
	err := postJSON(context.Background(), srv.URL, payload, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	val, _ := received["hello"].(string)
	if val != "world" {
		t.Errorf("received payload mismatch: %v", received)
	}
}

func TestPostJSON_Server400(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer srv.Close()

	err := postJSON(context.Background(), srv.URL, map[string]string{"a": "b"}, "")
	if err == nil {
		t.Error("expected error for 400 response")
	}
}

func TestPostJSON_InvalidURL(t *testing.T) {
	err := postJSON(context.Background(), "://bad-url", map[string]string{}, "")
	if err == nil {
		t.Error("expected error for invalid URL")
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// Slack color selection by severity
// ─────────────────────────────────────────────────────────────────────────────

func TestSlackColorBySeverity(t *testing.T) {
	colors := map[string]string{
		"critical":      "#ef4444",
		"warning":       "#f59e0b",
		"informational": "#3b82f6",
	}

	for severity, expectedColor := range colors {
		t.Run(severity, func(t *testing.T) {
			var capturedBody bytes.Buffer

			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				body, _ := io.ReadAll(r.Body)
				capturedBody.Write(body)
				w.WriteHeader(http.StatusOK)
			}))
			defer srv.Close()

			ch := channelWithURL("slack", srv.URL)
			inc := sampleIncident()
			inc.Severity = severity

			ctx := security.WithBypassSSRF(context.Background())
			_ = SendAlert(ctx, ch, inc)

			if !bytes.Contains(capturedBody.Bytes(), []byte(expectedColor)) {
				t.Errorf("expected color %q in payload for severity %q", expectedColor, severity)
			}
		})
	}
}
