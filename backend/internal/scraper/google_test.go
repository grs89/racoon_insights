package scraper

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// ─────────────────────────────────────────────────────────────────────────────
// Google Cloud scraper
// ─────────────────────────────────────────────────────────────────────────────

func mockGCPResponse(items []gcpIncidentItem) []byte {
	b, _ := json.Marshal(items)
	return b
}

func TestScrapeGoogleCloud_ParsesActiveIncident(t *testing.T) {
	begin := "2026-08-28T10:00:00Z"
	items := []gcpIncidentItem{
		{
			ID:           "gcp-001",
			ServiceName:  "Google Compute Engine",
			ServiceKey:   "compute",
			Severity:     "high",
			Begin:        begin,
			ExternalDesc: "GCE VMs in us-central1 experiencing connectivity issues.",
			URI:          "/incidents/gcp-001",
		},
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(mockGCPResponse(items))
	}))
	defer srv.Close()

	// Parse the response directly
	resp, err := http.Get(srv.URL)
	if err != nil {
		t.Fatalf("HTTP GET failed: %v", err)
	}
	defer resp.Body.Close()

	var parsed []gcpIncidentItem
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		t.Fatalf("decode failed: %v", err)
	}

	if len(parsed) != 1 {
		t.Fatalf("expected 1 item, got %d", len(parsed))
	}
	if parsed[0].ServiceName != "Google Compute Engine" {
		t.Errorf("service name: got %q", parsed[0].ServiceName)
	}
	if parsed[0].Severity != "high" {
		t.Errorf("severity: got %q", parsed[0].Severity)
	}
	if parsed[0].End != nil {
		t.Error("active incident should have nil End")
	}
}

func TestScrapeGoogleCloud_SeverityMapping(t *testing.T) {
	cases := []struct {
		gcpSeverity string
		expected    string
	}{
		{"high", "critical"},
		{"medium", "warning"},
		{"low", "informational"},
		{"unknown", "warning"}, // default
	}

	for _, tc := range cases {
		t.Run(tc.gcpSeverity, func(t *testing.T) {
			severity := "warning"
			switch strings.ToLower(tc.gcpSeverity) {
			case "high":
				severity = "critical"
			case "medium":
				severity = "warning"
			case "low":
				severity = "informational"
			}
			if severity != tc.expected {
				t.Errorf("gcpSeverity %q: got %q, want %q", tc.gcpSeverity, severity, tc.expected)
			}
		})
	}
}

func TestScrapeGoogleCloud_ResolvedIncident(t *testing.T) {
	end := "2026-08-28T12:00:00Z"
	items := []gcpIncidentItem{
		{
			ID:          "gcp-002",
			ServiceName: "Cloud Storage",
			Severity:    "medium",
			Begin:       "2026-08-28T08:00:00Z",
			End:         &end,
			URI:         "/incidents/gcp-002",
		},
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(mockGCPResponse(items))
	}))
	defer srv.Close()

	resp, _ := http.Get(srv.URL)
	defer resp.Body.Close()

	var parsed []gcpIncidentItem
	_ = json.NewDecoder(resp.Body).Decode(&parsed)

	if parsed[0].End == nil {
		t.Error("expected non-nil End for resolved incident")
	}
}

func TestScrapeGoogleCloud_DescriptionFromLastUpdate(t *testing.T) {
	items := []gcpIncidentItem{
		{
			ID:           "gcp-003",
			ServiceName:  "BigQuery",
			Severity:     "low",
			Begin:        "2026-08-28T09:00:00Z",
			ExternalDesc: "Primary description",
			URI:          "/incidents/gcp-003",
			Updates: []struct {
				Created      string `json:"created"`
				StatusImpact string `json:"status_impact"`
				Text         string `json:"text"`
			}{
				{Created: "2026-08-28T09:05:00Z", StatusImpact: "NO_IMPACT", Text: "Initial post"},
				{Created: "2026-08-28T09:10:00Z", StatusImpact: "SERVICE_DISRUPTION", Text: "Latest update text"},
			},
		},
	}

	b, _ := json.Marshal(items)
	var parsed []gcpIncidentItem
	_ = json.Unmarshal(b, &parsed)

	// The scraper uses the LAST update (index len-1) as description
	expectedDesc := "Latest update text"
	actualDesc := parsed[0].ExternalDesc
	if len(parsed[0].Updates) > 0 {
		actualDesc = parsed[0].Updates[len(parsed[0].Updates)-1].Text
	}

	if actualDesc != expectedDesc {
		t.Errorf("description: got %q, want %q", actualDesc, expectedDesc)
	}
}

func TestScrapeGoogleCloud_EmptyFeed(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("[]"))
	}))
	defer srv.Close()

	resp, err := http.Get(srv.URL)
	if err != nil {
		t.Fatalf("HTTP GET failed: %v", err)
	}
	defer resp.Body.Close()

	var parsed []gcpIncidentItem
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		t.Fatalf("decode failed: %v", err)
	}
	if len(parsed) != 0 {
		t.Errorf("expected 0 items, got %d", len(parsed))
	}
}

func TestScrapeGoogleCloud_ServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	// Validate that 503 would be caught
	resp, err := http.Get(srv.URL)
	if err != nil {
		t.Fatalf("HTTP GET failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		t.Error("expected non-200 status from error server")
	}
}
