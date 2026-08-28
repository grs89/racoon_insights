package alerts

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"racoon/backend/internal/db"
	"racoon/backend/internal/scraper"
)

var (
	cooldowns sync.Map // key: ruleID:incidentID, value: time.Time
)

func ProcessIncidents(ctx context.Context, incidents []scraper.Incident) {
	if db.Pool == nil {
		return
	}

	rules, err := ListRules(ctx)
	if err != nil {
		log.Printf("[ALERTS] Error loading rules: %v\n", err)
		return
	}

	channels, err := ListChannels(ctx)
	if err != nil {
		log.Printf("[ALERTS] Error loading channels: %v\n", err)
		return
	}

	channelMap := make(map[string]Channel)
	for _, ch := range channels {
		channelMap[ch.ID] = ch
	}

	for _, inc := range incidents {
		// Only trigger on active issues (not resolved)
		if inc.ResolvedAt != nil {
			continue
		}

		for _, rule := range rules {
			if !rule.Enabled {
				continue
			}

			// Match provider
			if rule.Provider != "all" && rule.Provider != "" && !strings.EqualFold(rule.Provider, inc.Provider) {
				continue
			}

			// Match severity
			matchedSeverity := false
			for _, s := range rule.SeverityFilter {
				if strings.EqualFold(s, inc.Severity) {
					matchedSeverity = true
					break
				}
			}
			if !matchedSeverity {
				continue
			}

			// Check cooldown
			cooldownKey := fmt.Sprintf("%s:%s", rule.ID, inc.ID)
			if lastSent, ok := cooldowns.Load(cooldownKey); ok {
				if time.Since(lastSent.(time.Time)) < time.Duration(rule.CooldownMinutes)*time.Minute {
					continue
				}
			}

			// Dispatch to configured channels
			for _, chID := range rule.ChannelIDs {
				ch, ok := channelMap[chID]
				if !ok || !ch.Enabled {
					continue
				}

				go func(targetRule Rule, targetCh Channel, targetInc scraper.Incident) {
					err := SendAlert(context.Background(), targetCh, targetInc)
					success := err == nil
					respText := "OK"
					if err != nil {
						respText = err.Error()
					}

					// Log to DB
					idHash := sha256.Sum256([]byte(fmt.Sprintf("%s-%s-%s-%d", targetRule.ID, targetInc.ID, targetCh.ID, time.Now().UnixNano())))
					histID := hex.EncodeToString(idHash[:12])

					_, _ = db.Pool.Exec(context.Background(), `
						INSERT INTO alert_history (id, rule_id, incident_id, channel_id, channel_name, provider, incident_title, sent_at, success, response)
						VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
					`, histID, targetRule.ID, targetInc.ID, targetCh.ID, targetCh.Name, targetInc.Provider, targetInc.Title, time.Now(), success, respText)

					if success {
						log.Printf("[ALERTS] Sent alert via %s for [%s] %s\n", targetCh.Name, targetInc.Provider, targetInc.Title)
					} else {
						log.Printf("[ALERTS] Failed sending alert via %s: %v\n", targetCh.Name, err)
					}
				}(rule, ch, inc)
			}

			cooldowns.Store(cooldownKey, time.Now())
		}
	}
}

func ListRules(ctx context.Context) ([]Rule, error) {
	rules := make([]Rule, 0)
	if db.Pool == nil {
		return rules, nil
	}
	rows, err := db.Pool.Query(ctx, "SELECT id, name, provider, severity_filter, channel_ids, enabled, cooldown_minutes, created_at, updated_at FROM alert_rules ORDER BY created_at DESC")
	if err != nil {
		return rules, err
	}
	defer rows.Close()

	for rows.Next() {
		var r Rule
		if err := rows.Scan(&r.ID, &r.Name, &r.Provider, &r.SeverityFilter, &r.ChannelIDs, &r.Enabled, &r.CooldownMinutes, &r.CreatedAt, &r.UpdatedAt); err != nil {
			return rules, err
		}
		rules = append(rules, r)
	}
	return rules, nil
}

func ListChannels(ctx context.Context) ([]Channel, error) {
	channels := make([]Channel, 0)
	if db.Pool == nil {
		return channels, nil
	}
	rows, err := db.Pool.Query(ctx, "SELECT id, name, type, config, enabled, created_at, updated_at FROM alert_channels ORDER BY created_at DESC")
	if err != nil {
		return channels, err
	}
	defer rows.Close()

	for rows.Next() {
		var ch Channel
		var cfgBytes []byte
		if err := rows.Scan(&ch.ID, &ch.Name, &ch.Type, &cfgBytes, &ch.Enabled, &ch.CreatedAt, &ch.UpdatedAt); err != nil {
			return channels, err
		}
		_ = json.Unmarshal(cfgBytes, &ch.Config)
		channels = append(channels, ch)
	}
	return channels, nil
}

func ListHistory(ctx context.Context, limit int) ([]HistoryItem, error) {
	items := make([]HistoryItem, 0)
	if db.Pool == nil {
		return items, nil
	}
	if limit <= 0 {
		limit = 50
	}
	rows, err := db.Pool.Query(ctx, `
		SELECT id, rule_id, incident_id, channel_id, channel_name, provider, incident_title, sent_at, success, response 
		FROM alert_history 
		ORDER BY sent_at DESC 
		LIMIT $1
	`, limit)
	if err != nil {
		return items, err
	}
	defer rows.Close()

	for rows.Next() {
		var item HistoryItem
		if err := rows.Scan(&item.ID, &item.RuleID, &item.IncidentID, &item.ChannelID, &item.ChannelName, &item.Provider, &item.IncidentTitle, &item.SentAt, &item.Success, &item.Response); err != nil {
			return items, err
		}
		items = append(items, item)
	}
	return items, nil
}
