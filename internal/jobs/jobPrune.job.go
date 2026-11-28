package jobs

import (
	"journal/internal/logger"
	"journal/internal/models"
	"time"

	"gorm.io/gorm"
)

// pruneJobs deletes finished jobs older than the retention period. A job's
// data holds email addresses and, for feedback, the message, unencrypted.
func pruneJobs() {
	n, err := deleteFinishedJobsBefore(DB(), time.Now().UTC().Add(-models.JobRetention))
	if err != nil {
		logger.Error("Error pruning jobs", "error", err.Error())
		return
	}
	if n > 0 {
		logger.Info("Pruned jobs", "rows", n)
	}
}

// deleteFinishedJobsBefore hard-deletes jobs that were processed, or ran out of
// retries, before cutoff. Jobs still waiting or retrying are left alone.
func deleteFinishedJobsBefore(db *gorm.DB, cutoff time.Time) (int64, error) {
	res := db.Unscoped().
		Where("processed_at < ? OR (processed_at IS NULL AND retries > ? AND attempted_at < ?)", cutoff, maxRetries, cutoff).
		Delete(&models.Job{})
	return res.RowsAffected, res.Error
}
