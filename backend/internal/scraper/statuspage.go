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

type StatuspageClient struct {
	BaseURL  string
	Provider string
}

var (
	GitHubClient     = StatuspageClient{BaseURL: "https://www.githubstatus.com", Provider: "github"}
	GitLabClient     = StatuspageClient{BaseURL: "https://status.gitlab.com", Provider: "gitlab"}
	CloudflareClient = StatuspageClient{BaseURL: "https://www.cloudflarestatus.com", Provider: "cloudflare"}
)

type spSummaryResp struct {
	Page struct {
		ID        string `json:"id"`
		Name      string `json:"name"`
		URL       string `json:"url"`
		UpdatedAt string `json:"updated_at"`
	} `json:"page"`
	Status struct {
		Indicator   string `json:"indicator"` // none, minor, major, critical
		Description string `json:"description"`
	} `json:"status"`
	Components []struct {
		ID          string `json:"id"`
		Name        string `json:"name"`
		Status      string `json:"status"` // operational, degraded_performance, partial_outage, major_outage
		Description string `json:"description"`
	} `json:"components"`
	Incidents []struct {
		ID             string `json:"id"`
		Name           string `json:"name"`
		Status         string `json:"status"` // investigating, identified, monitoring, resolved
		Impact         string `json:"impact"` // none, minor, major, critical
		CreatedAt      string `json:"created_at"`
		UpdatedAt      string `json:"updated_at"`
		ResolvedAt     *string `json:"resolved_at"`
		Shortlink      string `json:"shortlink"`
		IncidentUpdates []struct {
			Body      string `json:"body"`
			Status    string `json:"status"`
			CreatedAt string `json:"created_at"`
		} `json:"incident_updates"`
	} `json:"incidents"`
}

type statusIOResp struct {
	Result struct {
		StatusOverall struct {
			Status     string `json:"status"`
			StatusCode int    `json:"status_code"`
			Updated    string `json:"updated"`
		} `json:"status_overall"`
		Status []struct {
			ID         string `json:"id"`
			Name       string `json:"name"`
			Status     string `json:"status"`
			StatusCode int    `json:"status_code"`
			Updated    string `json:"updated"`
			Containers []struct {
				ID         string `json:"id"`
				Name       string `json:"name"`
				Status     string `json:"status"`
				StatusCode int    `json:"status_code"`
				Updated    string `json:"updated"`
			} `json:"containers"`
		} `json:"status"`
		Incidents []struct {
			ID            string `json:"_id"`
			Name          string `json:"name"`
			DatetimeOpen  string `json:"datetime_open"`
			DatetimeClosed *string `json:"datetime_closed"`
			Messages      []struct {
				Details  string `json:"details"`
				Datetime string `json:"datetime"`
			} `json:"messages"`
		} `json:"incidents"`
	} `json:"result"`
}

func (c *StatuspageClient) Scrape() ([]Incident, error) {
	if c.Provider == "gitlab" {
		return c.scrapeGitLabStatusIO()
	}

	client := &http.Client{Timeout: 15 * time.Second}
	url := fmt.Sprintf("%s/api/v2/summary.json", c.BaseURL)
	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("fetching %s status: %w", c.Provider, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s status API returned %d", c.Provider, resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading %s response: %w", c.Provider, err)
	}

	var data spSummaryResp
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, fmt.Errorf("decoding %s response: %w", c.Provider, err)
	}

	var incidents []Incident

	for _, inc := range data.Incidents {
		startedAt, _ := time.Parse(time.RFC3339, inc.CreatedAt)
		if startedAt.IsZero() {
			startedAt = time.Now()
		}

		var resolvedAt *time.Time
		if inc.ResolvedAt != nil && *inc.ResolvedAt != "" {
			t, err := time.Parse(time.RFC3339, *inc.ResolvedAt)
			if err == nil {
				resolvedAt = &t
			}
		}

		severity := "warning"
		switch strings.ToLower(inc.Impact) {
		case "critical", "major":
			severity = "critical"
		case "minor":
			severity = "warning"
		case "none":
			severity = "informational"
		}

		desc := ""
		if len(inc.IncidentUpdates) > 0 {
			desc = inc.IncidentUpdates[0].Body
		}

		regionKey := fmt.Sprintf("%s-global", c.Provider)
		lat, lon := geo.GetCoordinates(c.Provider, regionKey)

		incidents = append(incidents, Incident{
			ID:          fmt.Sprintf("%s-%s", c.Provider, inc.ID),
			Provider:    c.Provider,
			Service:     data.Page.Name,
			Region:      "global",
			Title:       inc.Name,
			Description: desc,
			Status:      inc.Status,
			Severity:    severity,
			Lat:         lat,
			Lon:         lon,
			StartedAt:   startedAt,
			ResolvedAt:  resolvedAt,
			SourceURL:   inc.Shortlink,
			RawData: map[string]interface{}{
				"impact": inc.Impact,
				"page":   data.Page.Name,
			},
		})
	}

	for _, comp := range data.Components {
		if comp.Status != "operational" && comp.Status != "" {
			severity := "warning"
			if strings.Contains(comp.Status, "major") {
				severity = "critical"
			}
			lat, lon := geo.GetCoordinates(c.Provider, comp.Name)

			incidents = append(incidents, Incident{
				ID:          fmt.Sprintf("%s-comp-%s", c.Provider, comp.ID),
				Provider:    c.Provider,
				Service:     comp.Name,
				Region:      "global",
				Title:       fmt.Sprintf("%s: %s", comp.Name, strings.ReplaceAll(comp.Status, "_", " ")),
				Description: comp.Description,
				Status:      "investigating",
				Severity:    severity,
				Lat:         lat,
				Lon:         lon,
				StartedAt:   time.Now(),
				ResolvedAt:  nil,
				SourceURL:   c.BaseURL,
			})
		}
	}

	return incidents, nil
}

func (c *StatuspageClient) scrapeGitLabStatusIO() ([]Incident, error) {
	client := &http.Client{Timeout: 15 * time.Second}
	url := "https://status.gitlab.com/1.0/status/5b36dc6502d06804c08349f7"
	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("fetching gitlab status: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("gitlab status.io API returned %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading gitlab response: %w", err)
	}

	var data statusIOResp
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, fmt.Errorf("decoding gitlab response: %w", err)
	}

	var incidents []Incident

	// Parse active incidents
	for _, inc := range data.Result.Incidents {
		startedAt, _ := time.Parse("2006-01-02T15:04:05.000Z", inc.DatetimeOpen)
		if startedAt.IsZero() {
			startedAt = time.Now()
		}

		var resolvedAt *time.Time
		status := "investigating"
		if inc.DatetimeClosed != nil && *inc.DatetimeClosed != "" {
			t, err := time.Parse("2006-01-02T15:04:05.000Z", *inc.DatetimeClosed)
			if err == nil {
				resolvedAt = &t
				status = "resolved"
			}
		}

		desc := ""
		if len(inc.Messages) > 0 {
			desc = inc.Messages[0].Details
		}

		lat, lon := geo.GetCoordinates("gitlab", "gitlab-global")

		incidents = append(incidents, Incident{
			ID:          fmt.Sprintf("gitlab-%s", inc.ID),
			Provider:    "gitlab",
			Service:     "GitLab",
			Region:      "global",
			Title:       inc.Name,
			Description: desc,
			Status:      status,
			Severity:    "warning",
			Lat:         lat,
			Lon:         lon,
			StartedAt:   startedAt,
			ResolvedAt:  resolvedAt,
			SourceURL:   "https://status.gitlab.com",
		})
	}

	// Parse degraded components (status_code != 100)
	for _, comp := range data.Result.Status {
		if comp.StatusCode != 100 && comp.Status != "Operational" {
			severity := "warning"
			if comp.StatusCode >= 400 {
				severity = "critical"
			}
			lat, lon := geo.GetCoordinates("gitlab", comp.Name)
			incidents = append(incidents, Incident{
				ID:          fmt.Sprintf("gitlab-comp-%s", comp.ID),
				Provider:    "gitlab",
				Service:     comp.Name,
				Region:      "global",
				Title:       fmt.Sprintf("GitLab %s: %s", comp.Name, comp.Status),
				Description: fmt.Sprintf("Service component %s reported status: %s", comp.Name, comp.Status),
				Status:      "investigating",
				Severity:    severity,
				Lat:         lat,
				Lon:         lon,
				StartedAt:   time.Now(),
				ResolvedAt:  nil,
				SourceURL:   "https://status.gitlab.com",
			})
		}
	}

	return incidents, nil
}
