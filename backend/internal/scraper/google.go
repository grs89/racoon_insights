package scraper

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"racoon/backend/internal/geo"
)

type gcpIncidentItem struct {
	ID           string `json:"id"`
	ServiceName  string `json:"service_name"`
	ServiceKey   string `json:"service_key"`
	Severity     string `json:"severity"` // low, medium, high
	Begin        string `json:"begin"`
	End          *string `json:"end"`
	ExternalDesc string `json:"external_desc"`
	URI          string `json:"uri"`
	Updates      []struct {
		Created      string `json:"created"`
		StatusImpact string `json:"status_impact"`
		Text         string `json:"text"`
	} `json:"updates"`
}

func ScrapeGoogleCloud(targetRegions []string) ([]Incident, error) {
	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Get("https://status.cloud.google.com/incidents.json")
	if err != nil {
		return nil, fmt.Errorf("fetching google cloud status: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("google cloud status API returned %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading google cloud response: %w", err)
	}

	var rawIncidents []gcpIncidentItem
	if err := json.Unmarshal(body, &rawIncidents); err != nil {
		return nil, fmt.Errorf("decoding google cloud response: %w", err)
	}

	var incidents []Incident

	// Limit to the most recent 30 items or active ones
	count := 0
	for _, inc := range rawIncidents {
		if count > 30 && inc.End != nil {
			continue
		}
		count++

		startedAt, _ := time.Parse(time.RFC3339, inc.Begin)
		if startedAt.IsZero() {
			startedAt = time.Now()
		}

		var resolvedAt *time.Time
		status := "investigating"
		if inc.End != nil && *inc.End != "" {
			t, err := time.Parse(time.RFC3339, *inc.End)
			if err == nil {
				resolvedAt = &t
				status = "resolved"
			}
		}

		severity := "warning"
		switch strings.ToLower(inc.Severity) {
		case "high":
			severity = "critical"
		case "medium":
			severity = "warning"
		case "low":
			severity = "informational"
		}

		desc := inc.ExternalDesc
		if len(inc.Updates) > 0 {
			desc = inc.Updates[len(inc.Updates)-1].Text
		}

		region := "us-central1"
		lat, lon := geo.GetCoordinates("google", region)

		incidents = append(incidents, Incident{
			ID:          fmt.Sprintf("gcp-%s", inc.ID),
			Provider:    "google",
			Service:     inc.ServiceName,
			Region:      region,
			Title:       fmt.Sprintf("%s Incident", inc.ServiceName),
			Description: desc,
			Status:      status,
			Severity:    severity,
			Lat:         lat,
			Lon:         lon,
			StartedAt:   startedAt,
			ResolvedAt:  resolvedAt,
			SourceURL:   fmt.Sprintf("https://status.cloud.google.com%s", inc.URI),
			RawData: map[string]interface{}{
				"service_key": inc.ServiceKey,
				"severity":    inc.Severity,
			},
		})
	}

	return incidents, nil
}
