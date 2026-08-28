package alerts

import (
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

func TestSendWebhook_CloudEventsV1(t *testing.T) {
	var received CloudEvent
	var receivedSig string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &received)
		receivedSig = r.Header.Get("X-Hub-Signature-256")
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	ch := Channel{
		ID:   "ch-ce-01",
		Name: "CloudEvents Receiver",
		Type: "webhook",
		Config: map[string]interface{}{
			"url":    srv.URL,
			"secret": "test-signature-secret",
		},
		Enabled: true,
	}

	inc := scraper.Incident{
		ID:          "inc-99",
		Provider:    "google",
		Service:     "Compute Engine",
		Region:      "us-central1",
		Title:       "GCE Outage",
		Status:      "investigating",
		Severity:    "critical",
		StartedAt:   time.Now(),
	}

	ctx := security.WithBypassSSRF(context.Background())
	err := SendAlert(ctx, ch, inc)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Verify CloudEvents v1.0 standard fields
	if received.SpecVersion != "1.0" {
		t.Errorf("specversion: got %q, want %q", received.SpecVersion, "1.0")
	}
	if received.Type != "io.racoon.health.incident.detected" {
		t.Errorf("type: got %q", received.Type)
	}
	if received.Data.ID != "inc-99" {
		t.Errorf("incident ID in data: got %q", received.Data.ID)
	}
	if received.Subject != "inc-99" {
		t.Errorf("subject: got %q", received.Subject)
	}

	// Verify HMAC signature header was sent
	if !strings.HasPrefix(receivedSig, "sha256=") {
		t.Errorf("expected X-Hub-Signature-256 header starting with 'sha256=', got: %q", receivedSig)
	}
}

func TestSendAlert_AntiSSRF_Blocked(t *testing.T) {
	// Trying to alert to AWS metadata endpoint
	ch := Channel{
		ID:   "ch-evil-01",
		Name: "SSRF Attempt",
		Type: "webhook",
		Config: map[string]interface{}{
			"url": "http://169.254.169.254/latest/meta-data/",
		},
		Enabled: true,
	}

	inc := scraper.Incident{
		ID:       "inc-01",
		Provider: "aws",
		Title:    "Test",
	}

	err := SendAlert(context.Background(), ch, inc)
	if err == nil {
		t.Error("expected error for SSRF target, got nil")
	}
	if !strings.Contains(err.Error(), "SSRF") && !strings.Contains(err.Error(), "prohibited") {
		t.Errorf("error should mention SSRF protection, got: %v", err)
	}
}
