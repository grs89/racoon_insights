package poller

import (
	"context"
	"log/slog"
	"time"

	"racoon/backend/internal/config"
	"racoon/backend/internal/db"
	"racoon/backend/internal/telemetry"
)

// StartRetentionWorker runs a periodic background worker that purges expired historical records
func StartRetentionWorker(ctx context.Context) {
	go func() {
		// Run once shortly after startup
		time.Sleep(30 * time.Second)
		runRetentionPurge(ctx)

		ticker := time.NewTicker(6 * time.Hour)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				runRetentionPurge(ctx)
			}
		}
	}()
}

func runRetentionPurge(ctx context.Context) {
	if db.Pool == nil {
		return
	}

	cfg := config.Get()
	retentionDays := cfg.RetentionDays
	if retentionDays <= 0 {
		retentionDays = 30
	}

	purgeCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	// 1. Purge resolved incidents older than retentionDays
	resInc, err := db.Pool.Exec(purgeCtx, `
		DELETE FROM incidents 
		WHERE resolved_at IS NOT NULL 
		  AND resolved_at < NOW() - (INTERVAL '1 day' * $1)
	`, retentionDays)

	var purgedIncidents int64
	if err == nil {
		purgedIncidents = resInc.RowsAffected()
	} else {
		telemetry.Logger.Error("Failed to purge expired incidents", slog.String("error", err.Error()))
	}

	// 2. Purge alert dispatch history older than retentionDays
	resHist, err := db.Pool.Exec(purgeCtx, `
		DELETE FROM alert_history 
		WHERE sent_at < NOW() - (INTERVAL '1 day' * $1)
	`, retentionDays)

	var purgedHistory int64
	if err == nil {
		purgedHistory = resHist.RowsAffected()
	} else {
		telemetry.Logger.Error("Failed to purge expired alert history", slog.String("error", err.Error()))
	}

	if purgedIncidents > 0 || purgedHistory > 0 {
		telemetry.Logger.Info(
			"Legal retention data purge completed",
			slog.Int("retention_days", retentionDays),
			slog.Int64("purged_incidents", purgedIncidents),
			slog.Int64("purged_alert_history", purgedHistory),
		)
	}
}
