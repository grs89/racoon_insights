package alerts

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net/http"
	"net/smtp"
	"strings"
	"time"

	"racoon/backend/internal/scraper"
	"racoon/backend/internal/security"
	"racoon/backend/internal/telemetry"
)

type Channel struct {
	ID        string                 `json:"id"`
	Name      string                 `json:"name"`
	Type      string                 `json:"type"` // slack, teams, email, webhook
	Config    map[string]interface{} `json:"config"`
	Enabled   bool                   `json:"enabled"`
	CreatedAt time.Time              `json:"created_at"`
	UpdatedAt time.Time              `json:"updated_at"`
}

type Rule struct {
	ID              string    `json:"id"`
	Name            string    `json:"name"`
	Provider        string    `json:"provider"` // all, aws, azure, github, gitlab, cloudflare, google
	SeverityFilter  []string  `json:"severity_filter"`
	ChannelIDs      []string  `json:"channel_ids"`
	Enabled         bool      `json:"enabled"`
	CooldownMinutes int       `json:"cooldown_minutes"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type HistoryItem struct {
	ID            string    `json:"id"`
	RuleID        string    `json:"rule_id"`
	IncidentID    string    `json:"incident_id"`
	ChannelID     string    `json:"channel_id"`
	ChannelName   string    `json:"channel_name"`
	Provider      string    `json:"provider"`
	IncidentTitle string    `json:"incident_title"`
	SentAt        time.Time `json:"sent_at"`
	Success       bool      `json:"success"`
	Response      string    `json:"response"`
}

// CloudEvent standard envelope (CNCF CloudEvents v1.0 specification)
type CloudEvent struct {
	SpecVersion     string                 `json:"specversion"`
	ID              string                 `json:"id"`
	Source          string                 `json:"source"`
	Type            string                 `json:"type"`
	Subject         string                 `json:"subject"`
	Time            string                 `json:"time"`
	DataContentType string                 `json:"datacontenttype"`
	CorrelationID   string                 `json:"correlationid,omitempty"`
	Data            scraper.Incident       `json:"data"`
}

func SendAlert(ctx context.Context, ch Channel, inc scraper.Incident) error {
	switch strings.ToLower(ch.Type) {
	case "slack":
		return sendSlack(ctx, ch, inc)
	case "teams":
		return sendTeams(ctx, ch, inc)
	case "email":
		return sendEmail(ctx, ch, inc)
	case "webhook":
		return sendWebhook(ctx, ch, inc)
	default:
		return fmt.Errorf("unsupported channel type: %s", ch.Type)
	}
}

func sendSlack(ctx context.Context, ch Channel, inc scraper.Incident) error {
	targetURL, _ := ch.Config["url"].(string)
	if targetURL == "" {
		return fmt.Errorf("slack webhook url is required")
	}

	if err := security.ValidateURLAntiSSRF(ctx, targetURL); err != nil {
		return fmt.Errorf("SSRF check failed: %w", err)
	}

	color := "#ef4444" // red for critical
	if inc.Severity == "warning" {
		color = "#f59e0b" // orange
	} else if inc.Severity == "informational" {
		color = "#3b82f6" // blue
	}

	payload := map[string]interface{}{
		"text": fmt.Sprintf("🚨 [%s] %s incident: %s", strings.ToUpper(inc.Provider), strings.ToUpper(inc.Severity), inc.Title),
		"attachments": []map[string]interface{}{
			{
				"color": color,
				"fields": []map[string]interface{}{
					{"title": "Provider", "value": strings.ToUpper(inc.Provider), "short": true},
					{"title": "Service", "value": inc.Service, "short": true},
					{"title": "Region", "value": inc.Region, "short": true},
					{"title": "Status", "value": inc.Status, "short": true},
					{"title": "Started At", "value": inc.StartedAt.Format(time.RFC822), "short": true},
					{"title": "Severity", "value": strings.ToUpper(inc.Severity), "short": true},
				},
				"text":      inc.Description,
				"title_link": inc.SourceURL,
			},
		},
	}

	return postJSON(ctx, targetURL, payload, "")
}

func sendTeams(ctx context.Context, ch Channel, inc scraper.Incident) error {
	targetURL, _ := ch.Config["url"].(string)
	if targetURL == "" {
		return fmt.Errorf("teams webhook url is required")
	}

	if err := security.ValidateURLAntiSSRF(ctx, targetURL); err != nil {
		return fmt.Errorf("SSRF check failed: %w", err)
	}

	payload := map[string]interface{}{
		"@type":      "MessageCard",
		"@context":   "http://schema.org/extensions",
		"themeColor": "ef4444",
		"summary":    fmt.Sprintf("[%s] %s: %s", strings.ToUpper(inc.Provider), strings.ToUpper(inc.Severity), inc.Title),
		"sections": []map[string]interface{}{
			{
				"activityTitle":    fmt.Sprintf("🚨 [%s] %s", strings.ToUpper(inc.Provider), inc.Title),
				"activitySubtitle": fmt.Sprintf("Service: %s | Region: %s | Severity: %s", inc.Service, inc.Region, inc.Severity),
				"text":             inc.Description,
				"facts": []map[string]string{
					{"name": "Status", "value": inc.Status},
					{"name": "Started", "value": inc.StartedAt.Format(time.RFC822)},
				},
			},
		},
	}

	return postJSON(ctx, targetURL, payload, "")
}

func sendWebhook(ctx context.Context, ch Channel, inc scraper.Incident) error {
	targetURL, _ := ch.Config["url"].(string)
	if targetURL == "" {
		return fmt.Errorf("webhook url is required")
	}

	if err := security.ValidateURLAntiSSRF(ctx, targetURL); err != nil {
		return fmt.Errorf("SSRF check failed: %w", err)
	}

	corrID := telemetry.GetCorrelationID(ctx)
	if corrID == "" {
		corrID = telemetry.GenerateCorrelationID()
	}

	// Format as official CNCF CloudEvents v1.0 Specification
	event := CloudEvent{
		SpecVersion:     "1.0",
		ID:              fmt.Sprintf("evt-%s-%d", inc.ID, time.Now().UnixNano()),
		Source:          "https://racoon.internal/api/alerts",
		Type:            "io.racoon.health.incident.detected",
		Subject:         inc.ID,
		Time:            time.Now().Format(time.RFC3339),
		DataContentType: "application/json",
		CorrelationID:   corrID,
		Data:            inc,
	}

	secret, _ := ch.Config["secret"].(string)
	return postJSON(ctx, targetURL, event, secret)
}

func sendEmail(ctx context.Context, ch Channel, inc scraper.Incident) error {
	smtpHost, _ := ch.Config["smtp_host"].(string)
	smtpPort, _ := ch.Config["smtp_port"].(string)
	username, _ := ch.Config["username"].(string)
	password, _ := ch.Config["password"].(string)
	from, _ := ch.Config["from"].(string)
	to, _ := ch.Config["to"].(string)

	if smtpHost == "" || to == "" {
		return fmt.Errorf("smtp_host and to email are required")
	}
	if smtpPort == "" {
		smtpPort = "587"
	}
	if from == "" {
		from = "racoon-alerts@local"
	}

	subject := fmt.Sprintf("Subject: [Racoon Alert] [%s] %s - %s\r\n", strings.ToUpper(inc.Provider), strings.ToUpper(inc.Severity), inc.Title)
	mime := "MIME-version: 1.0;\nContent-Type: text/html; charset=\"UTF-8\";\r\n\r\n"
	body := fmt.Sprintf(`
		<h2>🚨 Racoon Health Alert</h2>
		<p><strong>Provider:</strong> %s</p>
		<p><strong>Service:</strong> %s</p>
		<p><strong>Region:</strong> %s</p>
		<p><strong>Severity:</strong> %s</p>
		<p><strong>Status:</strong> %s</p>
		<p><strong>Started:</strong> %s</p>
		<p><strong>Details:</strong> %s</p>
		<p><a href="%s">View Source Status Page</a></p>
	`, inc.Provider, inc.Service, inc.Region, inc.Severity, inc.Status, inc.StartedAt.Format(time.RFC822), inc.Description, inc.SourceURL)

	msg := []byte(subject + mime + body)

	addr := fmt.Sprintf("%s:%s", smtpHost, smtpPort)
	auth := smtp.PlainAuth("", username, password, smtpHost)

	// If port 465, direct TLS
	if smtpPort == "465" {
		tlsConfig := &tls.Config{
			ServerName: smtpHost,
		}
		conn, err := tls.Dial("tcp", addr, tlsConfig)
		if err != nil {
			return err
		}
		defer conn.Close()

		c, err := smtp.NewClient(conn, smtpHost)
		if err != nil {
			return err
		}
		defer c.Close()

		if username != "" && password != "" {
			if err = c.Auth(auth); err != nil {
				return err
			}
		}
		if err = c.Mail(from); err != nil {
			return err
		}
		for _, recipient := range strings.Split(to, ",") {
			if err = c.Rcpt(strings.TrimSpace(recipient)); err != nil {
				return err
			}
		}
		w, err := c.Data()
		if err != nil {
			return err
		}
		_, err = w.Write(msg)
		if err != nil {
			return err
		}
		return w.Close()
	}

	return smtp.SendMail(addr, auth, from, strings.Split(to, ","), msg)
}

func postJSON(ctx context.Context, targetURL string, data interface{}, secret string) error {
	body, err := json.Marshal(data)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", targetURL, bytes.NewBuffer(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/cloudevents+json; charset=utf-8")

	// Inject correlation ID
	corrID := telemetry.GetCorrelationID(ctx)
	if corrID != "" {
		req.Header.Set("X-Correlation-ID", corrID)
	}

	// If HMAC secret is provided, sign the payload (X-Hub-Signature-256)
	if secret != "" {
		sig := security.ComputeHMACSHA256(secret, body)
		req.Header.Set("X-Hub-Signature-256", sig)
	}

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("remote webhook returned status %d", resp.StatusCode)
	}

	return nil
}
