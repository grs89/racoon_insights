package scraper

import (
	"time"
)

type Incident struct {
	ID          string                 `json:"id"`
	Provider    string                 `json:"provider"` // aws, azure, github, gitlab, cloudflare, google
	Service     string                 `json:"service"`
	Region      string                 `json:"region"`
	Title       string                 `json:"title"`
	Description string                 `json:"description"`
	Status      string                 `json:"status"`   // investigating, identified, monitoring, resolved, operational
	Severity    string                 `json:"severity"` // critical, warning, informational, ok
	Lat         float64                `json:"lat"`
	Lon         float64                `json:"lon"`
	StartedAt   time.Time              `json:"started_at"`
	ResolvedAt  *time.Time             `json:"resolved_at,omitempty"`
	SourceURL   string                 `json:"source_url"`
	RawData     map[string]interface{} `json:"raw_data,omitempty"`
}

type ProviderSummary struct {
	Provider        string `json:"provider"`
	Name            string `json:"name"`
	Status          string `json:"status"` // operational, degraded, outage
	ActiveIncidents int    `json:"active_incidents"`
	TotalMonitored  int    `json:"total_monitored"`
	LastUpdated     string `json:"last_updated"`
}
