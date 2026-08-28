package poller

import (
	"context"
	"encoding/json"
	"log"
	"sync"
	"time"

	"racoon/backend/internal/alerts"
	"racoon/backend/internal/config"
	"racoon/backend/internal/db"
	"racoon/backend/internal/scraper"
)

type Store struct {
	mu           sync.RWMutex
	incidents    map[string][]scraper.Incident // provider -> incidents
	summaries    map[string]scraper.ProviderSummary
	lastUpdated  time.Time
	activePoller context.CancelFunc
}

var GlobalStore = &Store{
	incidents:   make(map[string][]scraper.Incident),
	summaries:   make(map[string]scraper.ProviderSummary),
	lastUpdated: time.Now(),
}

func (s *Store) Start(ctx context.Context) {
	s.mu.Lock()
	if s.activePoller != nil {
		s.activePoller()
	}
	pollCtx, cancel := context.WithCancel(ctx)
	s.activePoller = cancel
	s.mu.Unlock()

	log.Println("[POLLER] Starting multi-provider background poller...")

	// Initial immediate poll
	go s.PollAll(pollCtx)

	// Scheduled polling ticker
	go func() {
		cfg := config.Get()
		interval := cfg.PollInterval
		if interval < 15 {
			interval = 60
		}
		ticker := time.NewTicker(time.Duration(interval) * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-pollCtx.Done():
				log.Println("[POLLER] Poller stopped")
				return
			case <-ticker.C:
				s.PollAll(pollCtx)
			}
		}
	}()
}

func (s *Store) Restart(ctx context.Context) {
	s.Start(ctx)
}

func (s *Store) PollAll(ctx context.Context) {
	cfg := config.Get()

	var wg sync.WaitGroup
	var collected []scraper.Incident
	var mu sync.Mutex

	// 1. AWS
	if p, ok := cfg.Providers["aws"]; !ok || p.Enabled {
		wg.Add(1)
		go func() {
			defer wg.Done()
			incs, err := scraper.ScrapeAWS(p.Regions, p.Services)
			if err != nil {
				log.Printf("[POLLER] Error scraping AWS: %v\n", err)
				return
			}
			s.updateProviderData("aws", "Amazon Web Services", incs)
			mu.Lock()
			collected = append(collected, incs...)
			mu.Unlock()
		}()
	}

	// 2. Azure
	if p, ok := cfg.Providers["azure"]; !ok || p.Enabled {
		wg.Add(1)
		go func() {
			defer wg.Done()
			incs, err := scraper.ScrapeAzure(p.Regions)
			if err != nil {
				log.Printf("[POLLER] Error scraping Azure: %v\n", err)
				return
			}
			s.updateProviderData("azure", "Microsoft Azure", incs)
			mu.Lock()
			collected = append(collected, incs...)
			mu.Unlock()
		}()
	}

	// 3. GitHub
	if p, ok := cfg.Providers["github"]; !ok || p.Enabled {
		wg.Add(1)
		go func() {
			defer wg.Done()
			incs, err := scraper.GitHubClient.Scrape()
			if err != nil {
				log.Printf("[POLLER] Error scraping GitHub: %v\n", err)
				return
			}
			s.updateProviderData("github", "GitHub", incs)
			mu.Lock()
			collected = append(collected, incs...)
			mu.Unlock()
		}()
	}

	// 4. GitLab
	if p, ok := cfg.Providers["gitlab"]; !ok || p.Enabled {
		wg.Add(1)
		go func() {
			defer wg.Done()
			incs, err := scraper.GitLabClient.Scrape()
			if err != nil {
				log.Printf("[POLLER] Error scraping GitLab: %v\n", err)
				return
			}
			s.updateProviderData("gitlab", "GitLab", incs)
			mu.Lock()
			collected = append(collected, incs...)
			mu.Unlock()
		}()
	}

	// 5. Cloudflare
	if p, ok := cfg.Providers["cloudflare"]; !ok || p.Enabled {
		wg.Add(1)
		go func() {
			defer wg.Done()
			incs, err := scraper.CloudflareClient.Scrape()
			if err != nil {
				log.Printf("[POLLER] Error scraping Cloudflare: %v\n", err)
				return
			}
			s.updateProviderData("cloudflare", "Cloudflare", incs)
			mu.Lock()
			collected = append(collected, incs...)
			mu.Unlock()
		}()
	}

	// 6. Google Cloud
	if p, ok := cfg.Providers["google"]; !ok || p.Enabled {
		wg.Add(1)
		go func() {
			defer wg.Done()
			incs, err := scraper.ScrapeGoogleCloud(p.Regions)
			if err != nil {
				log.Printf("[POLLER] Error scraping Google Cloud: %v\n", err)
				return
			}
			s.updateProviderData("google", "Google Cloud", incs)
			mu.Lock()
			collected = append(collected, incs...)
			mu.Unlock()
		}()
	}

	wg.Wait()

	s.mu.Lock()
	s.lastUpdated = time.Now()
	s.mu.Unlock()

	// Persist to Postgres & trigger alerts
	if len(collected) > 0 {
		go s.persistIncidents(collected)
		go alerts.ProcessIncidents(ctx, collected)
	}
}

func (s *Store) updateProviderData(provider, name string, incs []scraper.Incident) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.incidents[provider] = incs

	activeCount := 0
	overallStatus := "operational"

	for _, inc := range incs {
		if inc.ResolvedAt == nil {
			activeCount++
			if inc.Severity == "critical" {
				overallStatus = "outage"
			} else if overallStatus != "outage" {
				overallStatus = "degraded"
			}
		}
	}

	s.summaries[provider] = scraper.ProviderSummary{
		Provider:        provider,
		Name:            name,
		Status:          overallStatus,
		ActiveIncidents: activeCount,
		TotalMonitored:  len(incs),
		LastUpdated:     time.Now().Format(time.RFC3339),
	}
}

func (s *Store) persistIncidents(incidents []scraper.Incident) {
	if db.Pool == nil {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	for _, inc := range incidents {
		rawJSON, _ := json.Marshal(inc.RawData)
		_, err := db.Pool.Exec(ctx, `
			INSERT INTO incidents (id, provider, service, region, title, description, status, severity, lat, lon, started_at, resolved_at, source_url, raw_data, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, NOW())
			ON CONFLICT (id) DO UPDATE SET 
				status = EXCLUDED.status, 
				severity = EXCLUDED.severity, 
				resolved_at = EXCLUDED.resolved_at,
				description = EXCLUDED.description,
				updated_at = NOW()
		`, inc.ID, inc.Provider, inc.Service, inc.Region, inc.Title, inc.Description, inc.Status, inc.Severity, inc.Lat, inc.Lon, inc.StartedAt, inc.ResolvedAt, inc.SourceURL, rawJSON)

		if err != nil {
			log.Printf("[POLLER] Error saving incident %s: %v\n", inc.ID, err)
		}
	}
}

func (s *Store) GetAll() map[string]interface{} {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var allIncidents []scraper.Incident
	for _, incs := range s.incidents {
		allIncidents = append(allIncidents, incs...)
	}

	return map[string]interface{}{
		"providers":    s.incidents,
		"summaries":    s.summaries,
		"all":          allIncidents,
		"last_fetched": s.lastUpdated.Format(time.RFC3339),
	}
}

func (s *Store) GetByProvider(provider string) []scraper.Incident {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.incidents[provider]
}
