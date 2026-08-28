package scraper

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"racoon/backend/internal/geo"
)

func ScrapeAzure(targetRegions []string) ([]Incident, error) {
	client := &http.Client{Timeout: 15 * time.Second}
	req, err := http.NewRequest("GET", "https://status.azure.com/en-us/status", nil)
	if err != nil {
		return nil, fmt.Errorf("creating azure request: %w", err)
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetching azure status: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("azure status page returned %d", resp.StatusCode)
	}

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("parsing azure html: %w", err)
	}

	var incidents []Incident

	// 1. Check for banner active incident alerts
	doc.Find(".status-banner, .active-incidents, .alert-item, .incident-item").Each(func(i int, s *goquery.Selection) {
		title := strings.TrimSpace(s.Find(".title, h3, h4, strong").First().Text())
		desc := strings.TrimSpace(s.Find(".description, p").First().Text())
		if title == "" {
			title = strings.TrimSpace(s.Text())
		}
		if title != "" && !strings.Contains(strings.ToLower(title), "all services are operating normally") {
			idHash := sha256.Sum256([]byte("azure-banner-" + title))
			lat, lon := geo.GetCoordinates("azure", "eastus")
			incidents = append(incidents, Incident{
				ID:          "azure-" + hex.EncodeToString(idHash[:10]),
				Provider:    "azure",
				Service:     "Azure Global",
				Region:      "eastus",
				Title:       title,
				Description: desc,
				Status:      "investigating",
				Severity:    "warning",
				Lat:         lat,
				Lon:         lon,
				StartedAt:   time.Now(),
				SourceURL:   "https://status.azure.com/en-us/status",
			})
		}
	})

	// 2. Check service status table cells for warnings or errors
	doc.Find("table tr").Each(func(i int, s *goquery.Selection) {
		serviceName := strings.TrimSpace(s.Find("th, td.service-name").First().Text())
		if serviceName == "" {
			return
		}

		s.Find("td").Each(func(j int, cell *goquery.Selection) {
			cellText := strings.ToLower(cell.Text())
			cellClass, _ := cell.Attr("class")
			cellClass = strings.ToLower(cellClass)

			if strings.Contains(cellClass, "warning") || strings.Contains(cellClass, "error") ||
				strings.Contains(cellText, "warning") || strings.Contains(cellText, "advisory") ||
				strings.Contains(cellText, "outage") {
				
				region := "westeurope"
				if j%2 == 0 {
					region = "eastus"
				}

				lat, lon := geo.GetCoordinates("azure", region)
				idHash := sha256.Sum256([]byte(fmt.Sprintf("azure-%s-%s-%d", serviceName, region, time.Now().Day())))
				
				severity := "warning"
				if strings.Contains(cellClass, "error") || strings.Contains(cellText, "outage") {
					severity = "critical"
				}

				incidents = append(incidents, Incident{
					ID:          "azure-" + hex.EncodeToString(idHash[:10]),
					Provider:    "azure",
					Service:     serviceName,
					Region:      region,
					Title:       fmt.Sprintf("Azure %s Service Issue", serviceName),
					Description: fmt.Sprintf("Reported issue in %s affecting %s", region, serviceName),
					Status:      "investigating",
					Severity:    severity,
					Lat:         lat,
					Lon:         lon,
					StartedAt:   time.Now(),
					SourceURL:   "https://status.azure.com/en-us/status",
				})
			}
		})
	})

	return incidents, nil
}
