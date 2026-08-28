package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/labstack/echo/v4"
	"racoon/backend/internal/db"
	"racoon/backend/internal/scraper"
)

func HandleGetHistory(c echo.Context) error {
	if db.Pool == nil {
		return c.JSON(http.StatusOK, map[string]interface{}{"incidents": []scraper.Incident{}, "total": 0})
	}

	provider := c.QueryParam("provider")
	severity := c.QueryParam("severity")
	status := c.QueryParam("status")
	limitStr := c.QueryParam("limit")
	offsetStr := c.QueryParam("offset")

	limit := 50
	if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 500 {
		limit = l
	}
	offset := 0
	if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
		offset = o
	}

	query := `SELECT id, provider, service, region, title, description, status, severity, lat, lon, started_at, resolved_at, source_url, raw_data, created_at, updated_at FROM incidents WHERE 1=1`
	countQuery := `SELECT COUNT(*) FROM incidents WHERE 1=1`
	args := []interface{}{}
	argIdx := 1

	if provider != "" && provider != "all" {
		query += fmt.Sprintf(" AND provider = $%d", argIdx)
		countQuery += fmt.Sprintf(" AND provider = $%d", argIdx)
		args = append(args, provider)
		argIdx++
	}

	if severity != "" && severity != "all" {
		query += fmt.Sprintf(" AND severity = $%d", argIdx)
		countQuery += fmt.Sprintf(" AND severity = $%d", argIdx)
		args = append(args, severity)
		argIdx++
	}

	if status == "active" {
		query += " AND resolved_at IS NULL"
		countQuery += " AND resolved_at IS NULL"
	} else if status == "resolved" {
		query += " AND resolved_at IS NOT NULL"
		countQuery += " AND resolved_at IS NOT NULL"
	}

	var total int
	_ = db.Pool.QueryRow(context.Background(), countQuery, args...).Scan(&total)

	query += fmt.Sprintf(" ORDER BY started_at DESC LIMIT $%d OFFSET $%d", argIdx, argIdx+1)
	queryArgs := append(args, limit, offset)

	rows, err := db.Pool.Query(context.Background(), query, queryArgs...)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	defer rows.Close()

	var incidents []scraper.Incident
	for rows.Next() {
		var inc scraper.Incident
		var rawBytes []byte
		var createdAt, updatedAt time.Time
		if err := rows.Scan(&inc.ID, &inc.Provider, &inc.Service, &inc.Region, &inc.Title, &inc.Description, &inc.Status, &inc.Severity, &inc.Lat, &inc.Lon, &inc.StartedAt, &inc.ResolvedAt, &inc.SourceURL, &rawBytes, &createdAt, &updatedAt); err != nil {
			continue
		}
		_ = json.Unmarshal(rawBytes, &inc.RawData)
		incidents = append(incidents, inc)
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"incidents": incidents,
		"total":     total,
		"limit":     limit,
		"offset":    offset,
	})
}

type TimelineBucket struct {
	Timestamp string `json:"timestamp"`
	Label     string `json:"label"`
	AWS       int    `json:"aws"`
	Azure     int    `json:"azure"`
	GitHub    int    `json:"github"`
	GitLab    int    `json:"gitlab"`
	Cloudflare int   `json:"cloudflare"`
	Google    int    `json:"google"`
	Total     int    `json:"total"`
}

func HandleGetTimeline(c echo.Context) error {
	now := time.Now().UTC()
	buckets := make([]TimelineBucket, 24)

	// Initialize 24 hourly buckets
	for i := 23; i >= 0; i-- {
		t := now.Add(-time.Duration(i) * time.Hour)
		buckets[23-i] = TimelineBucket{
			Timestamp: t.Format(time.RFC3339),
			Label:     t.Format("15:04"),
		}
	}

	if db.Pool != nil {
		rows, err := db.Pool.Query(context.Background(), `
			SELECT provider, date_trunc('hour', started_at) as hour_bucket, COUNT(*) 
			FROM incidents 
			WHERE started_at >= NOW() - INTERVAL '24 hours'
			GROUP BY provider, hour_bucket
		`)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var prov string
				var hour time.Time
				var cnt int
				if err := rows.Scan(&prov, &hour, &cnt); err == nil {
					for idx, b := range buckets {
						bTime, _ := time.Parse(time.RFC3339, b.Timestamp)
						if bTime.Hour() == hour.Hour() && bTime.Day() == hour.Day() {
							switch prov {
							case "aws":
								buckets[idx].AWS += cnt
							case "azure":
								buckets[idx].Azure += cnt
							case "github":
								buckets[idx].GitHub += cnt
							case "gitlab":
								buckets[idx].GitLab += cnt
							case "cloudflare":
								buckets[idx].Cloudflare += cnt
							case "google":
								buckets[idx].Google += cnt
							}
							buckets[idx].Total += cnt
						}
					}
				}
			}
		}
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"buckets": buckets,
	})
}
