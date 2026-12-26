package service

import (
	"os"
	"strconv"
	"time"

	"rustdesk-api/model"
)

// StartLogRetention launches a background goroutine that periodically prunes
// audit and login logs older than retentionDays (overridable via
// RUSTDESK_API_LOG_RETENTION_DAYS; <= 0 disables pruning).
func StartLogRetention(defaultDays int) {
	days := defaultDays
	if raw := os.Getenv("RUSTDESK_API_LOG_RETENTION_DAYS"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil {
			days = parsed
		}
	}
	if days <= 0 {
		return
	}

	go func() {
		// Delay initial prune slightly so startup completes cleanly.
		time.Sleep(30 * time.Second)
		pruneOldLogs(days)

		ticker := time.NewTicker(24 * time.Hour)
		defer ticker.Stop()
		for range ticker.C {
			pruneOldLogs(days)
		}
	}()
}

func pruneOldLogs(days int) {
	if DB == nil || days <= 0 {
		return
	}
	cutoff := time.Now().AddDate(0, 0, -days)
	targets := []interface{}{
		&model.AuditConn{},
		&model.AuditFile{},
		&model.AuditAlarm{},
		&model.LoginLog{},
		&model.AdminAudit{},
	}
	for _, m := range targets {
		if err := DB.Where("created_at < ?", cutoff).Delete(m).Error; err != nil && Logger != nil {
			Logger.Warnf("log retention prune failed for %T: %v", m, err)
		}
	}
}
