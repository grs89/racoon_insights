package scraper

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"racoon/backend/internal/geo"
)

type awsRSS struct {
	XMLName xml.Name  `xml:"rss"`
	Channel awsChannel `xml:"channel"`
}

type awsChannel struct {
	Title string    `xml:"title"`
	Items []awsItem `xml:"item"`
}

type awsItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	PubDate     string `xml:"pubDate"`
	Guid        string `xml:"guid"`
	Description string `xml:"description"`
}

func ScrapeAWS(targetRegions, targetServices []string) ([]Incident, error) {
	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Get("https://status.aws.amazon.com/rss/all.rss")
	if err != nil {
		return nil, fmt.Errorf("fetching aws rss: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("aws rss returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading aws rss body: %w", err)
	}

	var rss awsRSS
	if err := xml.Unmarshal(body, &rss); err != nil {
		return nil, fmt.Errorf("unmarshaling aws rss: %w", err)
	}

	var incidents []Incident

	for _, item := range rss.Channel.Items {
		startedAt, _ := time.Parse(time.RFC1123, item.PubDate)
		if startedAt.IsZero() {
			startedAt, _ = time.Parse(time.RFC1123Z, item.PubDate)
		}
		if startedAt.IsZero() {
			startedAt = time.Now()
		}

		isResolved := strings.Contains(strings.ToLower(item.Title), "resolved")
		var resolvedAt *time.Time
		status := "investigating"
		severity := "warning"

		if isResolved {
			now := startedAt.Add(30 * time.Minute)
			resolvedAt = &now
			status = "resolved"
			severity = "informational"
		} else if strings.Contains(strings.ToLower(item.Title), "outage") || strings.Contains(strings.ToLower(item.Title), "disruption") {
			severity = "critical"
			status = "investigating"
		}

		service, region := parseAWSTitle(item.Title, item.Guid)

		// Filter if specified
		if len(targetRegions) > 0 && region != "" && !sliceContains(targetRegions, region) {
			continue
		}
		if len(targetServices) > 0 && service != "" && !matchesAnyService(targetServices, service) {
			continue
		}

		lat, lon := geo.GetCoordinates("aws", region)

		idHash := sha256.Sum256([]byte("aws-" + item.Guid + item.Title + item.PubDate))
		id := "aws-" + hex.EncodeToString(idHash[:12])

		incidents = append(incidents, Incident{
			ID:          id,
			Provider:    "aws",
			Service:     service,
			Region:      region,
			Title:       cleanHTML(item.Title),
			Description: cleanHTML(item.Description),
			Status:      status,
			Severity:    severity,
			Lat:         lat,
			Lon:         lon,
			StartedAt:   startedAt,
			ResolvedAt:  resolvedAt,
			SourceURL:   item.Link,
			RawData: map[string]interface{}{
				"guid": item.Guid,
			},
		})
	}

	return incidents, nil
}

func parseAWSTitle(title, guid string) (service, region string) {
	// Try parsing from GUID e.g. "ec2-us-east-1" or "s3-us-west-2_12345"
	guidParts := strings.Split(guid, "#")
	if len(guidParts) > 0 {
		segment := strings.TrimPrefix(guidParts[len(guidParts)-1], "/")
		parts := strings.Split(segment, "_")
		if len(parts) > 0 {
			dashParts := strings.Split(parts[0], "-")
			if len(dashParts) >= 3 {
				// likely service-region-e.g-1
				region = strings.Join(dashParts[len(dashParts)-3:], "-")
				service = strings.Join(dashParts[:len(dashParts)-3], "-")
			}
		}
	}

	if service == "" {
		// Try parsing from title "Service - Region" or "Service (Region)"
		reRegion := regexp.MustCompile(`\(([^)]+)\)`)
		matches := reRegion.FindStringSubmatch(title)
		if len(matches) > 1 {
			region = strings.TrimSpace(matches[1])
		}
		service = strings.TrimSpace(reRegion.ReplaceAllString(title, ""))
		service = strings.TrimPrefix(service, "[RESOLVED]")
		service = strings.TrimPrefix(service, "Service degradation - ")
		service = strings.TrimPrefix(service, "Informational message: ")
		service = strings.TrimSpace(service)
	}

	if service == "" {
		service = "AWS General"
	}
	if region == "" {
		region = "us-east-1"
	}

	return service, region
}

func cleanHTML(s string) string {
	re := regexp.MustCompile(`<[^>]*>`)
	cleaned := re.ReplaceAllString(s, "")
	return strings.TrimSpace(cleaned)
}

func sliceContains(slice []string, val string) bool {
	val = strings.ToLower(val)
	for _, item := range slice {
		if strings.ToLower(item) == val {
			return true
		}
	}
	return false
}

func matchesAnyService(targetServices []string, serviceName string) bool {
	serviceName = strings.ToLower(serviceName)
	for _, s := range targetServices {
		if strings.Contains(serviceName, strings.ToLower(s)) {
			return true
		}
	}
	return false
}
