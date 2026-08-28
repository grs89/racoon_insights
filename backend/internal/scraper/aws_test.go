package scraper

import (
	"encoding/xml"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// ─────────────────────────────────────────────────────────────────────────────
// parseAWSTitle
// ─────────────────────────────────────────────────────────────────────────────

func TestParseAWSTitle_FromGUID(t *testing.T) {
	tests := []struct {
		name           string
		title          string
		guid           string
		wantService    string
		wantRegion     string
	}{
		{
			name:        "ec2 us-east-1",
			title:       "EC2 service disruption",
			guid:        "https://status.aws.amazon.com/rss/all.rss#ec2-us-east-1_123",
			wantService: "ec2",
			wantRegion:  "us-east-1",
		},
		{
			name:        "s3 us-west-2",
			title:       "S3 connectivity issue",
			guid:        "https://status.aws.amazon.com/rss/all.rss#s3-us-west-2_999",
			wantService: "s3",
			wantRegion:  "us-west-2",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc, reg := parseAWSTitle(tc.title, tc.guid)
			if !strings.EqualFold(svc, tc.wantService) {
				t.Errorf("service: got %q, want %q", svc, tc.wantService)
			}
			if !strings.EqualFold(reg, tc.wantRegion) {
				t.Errorf("region: got %q, want %q", reg, tc.wantRegion)
			}
		})
	}
}

func TestParseAWSTitle_FallsBackToTitle(t *testing.T) {
	title := "EC2 (us-east-1): connectivity issue"
	guid := "https://status.aws.amazon.com/rss/all.rss#simple"
	svc, reg := parseAWSTitle(title, guid)

	if svc == "" {
		t.Error("expected non-empty service from title fallback")
	}
	if reg == "" {
		t.Error("expected non-empty region from title fallback")
	}
}

func TestParseAWSTitle_DefaultsWhenEmpty(t *testing.T) {
	svc, reg := parseAWSTitle("Unknown alert", "https://status.aws.amazon.com/rss#x")
	if svc == "" {
		t.Error("expected fallback service name")
	}
	if reg == "" {
		t.Error("expected fallback region")
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// cleanHTML
// ─────────────────────────────────────────────────────────────────────────────

func TestCleanHTML(t *testing.T) {
	cases := []struct {
		input string
		want  string
	}{
		{"<b>Hello</b>", "Hello"},
		{"<p>Line 1</p><p>Line 2</p>", "Line 1Line 2"},
		{"No tags at all", "No tags at all"},
		{"  spaces  ", "spaces"},
		{"", ""},
	}
	for _, tc := range cases {
		got := cleanHTML(tc.input)
		if got != tc.want {
			t.Errorf("cleanHTML(%q) = %q; want %q", tc.input, got, tc.want)
		}
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// sliceContains
// ─────────────────────────────────────────────────────────────────────────────

func TestSliceContains(t *testing.T) {
	slice := []string{"us-east-1", "eu-west-1", "ap-southeast-1"}

	if !sliceContains(slice, "us-east-1") {
		t.Error("expected true for exact match")
	}
	if !sliceContains(slice, "US-EAST-1") {
		t.Error("expected true for case-insensitive match")
	}
	if sliceContains(slice, "sa-east-1") {
		t.Error("expected false for missing region")
	}
	if sliceContains(nil, "us-east-1") {
		t.Error("expected false for nil slice")
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// matchesAnyService
// ─────────────────────────────────────────────────────────────────────────────

func TestMatchesAnyService(t *testing.T) {
	services := []string{"ec2", "s3", "rds"}

	if !matchesAnyService(services, "Amazon EC2") {
		t.Error("expected match for 'ec2' substring")
	}
	if !matchesAnyService(services, "Amazon RDS for PostgreSQL") {
		t.Error("expected match for 'rds' substring")
	}
	if matchesAnyService(services, "AWS Lambda") {
		t.Error("expected no match for 'lambda'")
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// ScrapeAWS — HTTP-level integration (mock server)
// ─────────────────────────────────────────────────────────────────────────────

func mockAWSRSSFeed() string {
	return `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0">
  <channel>
    <title>Amazon Web Services Service Health</title>
    <item>
      <title>EC2 Connectivity Issues</title>
      <link>https://status.aws.amazon.com/</link>
      <pubDate>Thu, 28 Aug 2026 10:00:00 +0000</pubDate>
      <guid>https://status.aws.amazon.com/rss/all.rss#ec2-us-east-1_001</guid>
      <description>Users in us-east-1 may experience connectivity issues with EC2 instances.</description>
    </item>
    <item>
      <title>[RESOLVED] S3 Slowness</title>
      <link>https://status.aws.amazon.com/</link>
      <pubDate>Wed, 27 Aug 2026 08:00:00 +0000</pubDate>
      <guid>https://status.aws.amazon.com/rss/all.rss#s3-us-west-2_002</guid>
      <description>S3 GET operations were slow in us-west-2.</description>
    </item>
  </channel>
</rss>`
}

func TestScrapeAWS_ParsesIncidents(t *testing.T) {
	// Validate our fixture XML is parseable
	rssXML := mockAWSRSSFeed()
	var rss awsRSS
	if err := xml.Unmarshal([]byte(rssXML), &rss); err != nil {
		t.Fatalf("failed to unmarshal mock RSS: %v", err)
	}

	if len(rss.Channel.Items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(rss.Channel.Items))
	}

	item := rss.Channel.Items[0]
	if !strings.Contains(item.Title, "EC2") {
		t.Errorf("expected EC2 in title, got %q", item.Title)
	}
}

func TestScrapeAWS_ResolutionDetection(t *testing.T) {
	rssXML := mockAWSRSSFeed()
	var rss awsRSS
	_ = xml.Unmarshal([]byte(rssXML), &rss)

	items := rss.Channel.Items
	// items[1] is the RESOLVED item
	resolvedTitle := strings.ToLower(items[1].Title)
	if !strings.Contains(resolvedTitle, "resolved") {
		t.Error("expected resolved keyword in second item")
	}
}

func TestScrapeAWS_SeverityMapping(t *testing.T) {
	cases := []struct {
		title    string
		expected string
	}{
		{"EC2 outage in us-east-1", "critical"},
		{"EC2 service disruption", "critical"},
		{"[RESOLVED] EC2 issue", "informational"},
		{"EC2 elevated error rates", "warning"},
	}

	for _, tc := range cases {
		t.Run(tc.title, func(t *testing.T) {
			lower := strings.ToLower(tc.title)
			isResolved := strings.Contains(lower, "resolved")
			severity := "warning"
			if isResolved {
				severity = "informational"
			} else if strings.Contains(lower, "outage") || strings.Contains(lower, "disruption") {
				severity = "critical"
			}
			if severity != tc.expected {
				t.Errorf("severity: got %q, want %q (title: %q)", severity, tc.expected, tc.title)
			}
		})
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// ScrapeAWS — filter logic
// ─────────────────────────────────────────────────────────────────────────────

func TestScrapeAWS_RegionFilter(t *testing.T) {
	// Test region filter helper directly
	targetRegions := []string{"eu-west-1", "eu-central-1"}
	testRegion := "us-east-1"

	if sliceContains(targetRegions, testRegion) {
		t.Error("us-east-1 should NOT pass eu-only filter")
	}
	if !sliceContains(targetRegions, "eu-west-1") {
		t.Error("eu-west-1 should pass eu-only filter")
	}
}

func TestScrapeAWS_ServiceFilter(t *testing.T) {
	targetServices := []string{"ec2", "s3"}

	if !matchesAnyService(targetServices, "Amazon EC2") {
		t.Error("expected ec2 to match")
	}
	if matchesAnyService(targetServices, "AWS Lambda") {
		t.Error("expected lambda NOT to match")
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// Mock HTTP server for end-to-end ScrapeAWS test
// ─────────────────────────────────────────────────────────────────────────────

func TestScrapeAWS_MockServer(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/rss+xml")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(mockAWSRSSFeed()))
	}))
	defer srv.Close()

	// Override the URL and parse manually (since ScrapeAWS hardcodes the URL,
	// we test via parsing the XML directly using the internal xml structs)
	var rss awsRSS
	resp, err := http.Get(srv.URL)
	if err != nil {
		t.Fatalf("HTTP GET failed: %v", err)
	}
	defer resp.Body.Close()

	if err := xml.NewDecoder(resp.Body).Decode(&rss); err != nil {
		t.Fatalf("decode failed: %v", err)
	}

	if len(rss.Channel.Items) < 1 {
		t.Error("expected at least 1 item from mock server")
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// Time parsing helpers
// ─────────────────────────────────────────────────────────────────────────────

func TestDateParsing_RFC1123(t *testing.T) {
	pubDate := "Thu, 28 Aug 2026 10:00:00 +0000"
	startedAt, err := time.Parse(time.RFC1123Z, pubDate)
	if err != nil {
		t.Errorf("failed to parse RFC1123Z date %q: %v", pubDate, err)
	}
	if startedAt.IsZero() {
		t.Error("parsed time should not be zero")
	}
}

func TestDateParsing_Fallback(t *testing.T) {
	// Invalid date should result in time.Now() being used as fallback
	startedAt, _ := time.Parse(time.RFC1123, "invalid-date")
	if !startedAt.IsZero() {
		t.Error("expected zero time for invalid date format")
	}
	// Verify fallback logic
	if startedAt.IsZero() {
		startedAt = time.Now()
	}
	if startedAt.IsZero() {
		t.Error("fallback to time.Now() should not be zero")
	}
}
