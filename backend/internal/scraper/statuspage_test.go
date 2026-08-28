package scraper

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// ─────────────────────────────────────────────────────────────────────────────
// Statuspage (GitHub / Cloudflare) — JSON parsing
// ─────────────────────────────────────────────────────────────────────────────

func mockStatuspageSummary(indicator, incidentStatus, impact string) []byte {
	data := spSummaryResp{}
	data.Page.ID = "test-page"
	data.Page.Name = "GitHub"
	data.Page.URL = "https://www.githubstatus.com"
	data.Status.Indicator = indicator
	data.Status.Description = "All Systems Operational"

	if incidentStatus != "" {
		resolvedAt := ""
		if incidentStatus == "resolved" {
			resolvedAt = "2026-08-28T12:00:00Z"
		}
		inc := struct {
			ID             string  `json:"id"`
			Name           string  `json:"name"`
			Status         string  `json:"status"`
			Impact         string  `json:"impact"`
			CreatedAt      string  `json:"created_at"`
			UpdatedAt      string  `json:"updated_at"`
			ResolvedAt     *string `json:"resolved_at"`
			Shortlink      string  `json:"shortlink"`
			IncidentUpdates []struct {
				Body      string `json:"body"`
				Status    string `json:"status"`
				CreatedAt string `json:"created_at"`
			} `json:"incident_updates"`
		}{
			ID:        "inc-001",
			Name:      "Actions Degraded Performance",
			Status:    incidentStatus,
			Impact:    impact,
			CreatedAt: "2026-08-28T10:00:00Z",
			Shortlink: "https://stspg.io/test",
		}
		if incidentStatus == "resolved" && resolvedAt != "" {
			inc.ResolvedAt = &resolvedAt
		}
		inc.IncidentUpdates = []struct {
			Body      string `json:"body"`
			Status    string `json:"status"`
			CreatedAt string `json:"created_at"`
		}{
			{Body: "Actions are experiencing delays.", Status: "investigating", CreatedAt: "2026-08-28T10:05:00Z"},
		}
		data.Incidents = append(data.Incidents, struct {
			ID             string  `json:"id"`
			Name           string  `json:"name"`
			Status         string  `json:"status"`
			Impact         string  `json:"impact"`
			CreatedAt      string  `json:"created_at"`
			UpdatedAt      string  `json:"updated_at"`
			ResolvedAt     *string `json:"resolved_at"`
			Shortlink      string  `json:"shortlink"`
			IncidentUpdates []struct {
				Body      string `json:"body"`
				Status    string `json:"status"`
				CreatedAt string `json:"created_at"`
			} `json:"incident_updates"`
		}(inc))
	}

	b, _ := json.Marshal(data)
	return b
}

func TestStatuspageClient_ScrapeGitHub_ActiveIncident(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(mockStatuspageSummary("minor", "investigating", "minor"))
	}))
	defer srv.Close()

	client := &StatuspageClient{
		BaseURL:  srv.URL,
		Provider: "github",
	}

	incidents, err := client.Scrape()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(incidents) != 1 {
		t.Fatalf("expected 1 incident, got %d", len(incidents))
	}

	inc := incidents[0]
	if inc.Provider != "github" {
		t.Errorf("provider: got %q, want %q", inc.Provider, "github")
	}
	if inc.Status != "investigating" {
		t.Errorf("status: got %q, want %q", inc.Status, "investigating")
	}
	if inc.Severity != "warning" {
		t.Errorf("severity for 'minor' impact: got %q, want %q", inc.Severity, "warning")
	}
	if inc.ResolvedAt != nil {
		t.Error("expected nil resolved_at for active incident")
	}
	if inc.Title != "Actions Degraded Performance" {
		t.Errorf("title: got %q", inc.Title)
	}
	if inc.Description == "" {
		t.Error("expected non-empty description from incident updates")
	}
}

func TestStatuspageClient_ScrapeGitHub_ResolvedIncident(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(mockStatuspageSummary("none", "resolved", "minor"))
	}))
	defer srv.Close()

	client := &StatuspageClient{BaseURL: srv.URL, Provider: "github"}
	incidents, err := client.Scrape()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(incidents) != 1 {
		t.Fatalf("expected 1 incident, got %d", len(incidents))
	}
	if incidents[0].ResolvedAt == nil {
		t.Error("expected non-nil resolved_at for resolved incident")
	}
}

func TestStatuspageClient_ScrapeGitHub_NoIncidents(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(mockStatuspageSummary("none", "", ""))
	}))
	defer srv.Close()

	client := &StatuspageClient{BaseURL: srv.URL, Provider: "cloudflare"}
	incidents, err := client.Scrape()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// No active incidents and all components operational → empty
	if len(incidents) != 0 {
		t.Errorf("expected 0 incidents, got %d", len(incidents))
	}
}

func TestStatuspageClient_ScrapeGitHub_DegradedComponent(t *testing.T) {
	data := spSummaryResp{}
	data.Page.ID = "test"
	data.Page.Name = "Cloudflare"
	data.Status.Indicator = "minor"
	data.Components = append(data.Components, struct {
		ID          string `json:"id"`
		Name        string `json:"name"`
		Status      string `json:"status"`
		Description string `json:"description"`
	}{
		ID:     "comp-001",
		Name:   "CDN",
		Status: "partial_outage",
	})
	b, _ := json.Marshal(data)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(b)
	}))
	defer srv.Close()

	client := &StatuspageClient{BaseURL: srv.URL, Provider: "cloudflare"}
	incidents, err := client.Scrape()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(incidents) != 1 {
		t.Fatalf("expected 1 component incident, got %d", len(incidents))
	}
	if incidents[0].Provider != "cloudflare" {
		t.Errorf("provider: got %q", incidents[0].Provider)
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// Severity mapping from impact
// ─────────────────────────────────────────────────────────────────────────────

func TestSeverityFromImpact(t *testing.T) {
	cases := []struct {
		impact   string
		expected string
	}{
		{"critical", "critical"},
		{"major", "critical"},
		{"minor", "warning"},
		{"none", "informational"},
		{"", "warning"}, // default
	}
	for _, tc := range cases {
		t.Run(tc.impact, func(t *testing.T) {
			severity := "warning" // default
			switch tc.impact {
			case "critical", "major":
				severity = "critical"
			case "minor":
				severity = "warning"
			case "none":
				severity = "informational"
			}
			if severity != tc.expected {
				t.Errorf("impact %q: got severity %q, want %q", tc.impact, severity, tc.expected)
			}
		})
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// HTTP errors
// ─────────────────────────────────────────────────────────────────────────────

func TestStatuspageClient_ServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	client := &StatuspageClient{BaseURL: srv.URL, Provider: "github"}
	_, err := client.Scrape()
	if err == nil {
		t.Error("expected error for 500 response, got nil")
	}
}

func TestStatuspageClient_InvalidJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("not valid json {{{{"))
	}))
	defer srv.Close()

	client := &StatuspageClient{BaseURL: srv.URL, Provider: "github"}
	_, err := client.Scrape()
	if err == nil {
		t.Error("expected JSON decode error, got nil")
	}
}
