package api

import (
	"log"
	"time"

	"streamliner/internal/models"
)

// StartScheduler launches a background goroutine that checks every minute
// for URL-based sources whose NextRefreshAt has passed and refreshes them.
func (h *Handler) StartScheduler() {
	go func() {
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			h.runScheduledRefreshes()
		}
	}()
}

func (h *Handler) runScheduledRefreshes() {
	var sources []models.Source
	now := time.Now()
	// A source with a schedule configured but no next_refresh_at (e.g. created
	// by an older Restore) is treated as due, so it heals itself.
	h.db.Where(
		"url != '' AND (refresh_cron != '' OR refresh_interval_hours > 0) AND (next_refresh_at IS NULL OR next_refresh_at <= ?)",
		now,
	).Find(&sources)

	for i := range sources {
		log.Printf("[scheduler] auto-refresh source %d (%s)", sources[i].ID, sources[i].Name)
		if err := h.doRefreshSource(&sources[i]); err != nil {
			log.Printf("[scheduler] failed to refresh source %d: %v", sources[i].ID, err)
		}
	}
}
