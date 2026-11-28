package jobs

import (
	"journal/internal/models"
	"journal/internal/testutil"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func pruneJobRow(t *testing.T, tx *gorm.DB, name string, processed, attempted *time.Time, retries int) {
	t.Helper()
	scheduled := time.Now().UTC().Add(-365 * 24 * time.Hour)
	job := &models.Job{
		Base:        &models.Base{CreatorID: &uuid.Nil, LastUpdaterID: &uuid.Nil},
		Type:        name,
		ProcessedAt: processed,
		AttemptedAt: attempted,
		ScheduledAt: &scheduled,
		Retries:     retries,
	}
	if err := tx.Create(job).Error; err != nil {
		t.Fatal(err)
	}
}

func TestDeleteFinishedJobsBefore(t *testing.T) {
	testutil.Tx(t, func(tx *gorm.DB) {
		cutoff := time.Now().UTC().Add(-models.JobRetention)
		old, recent := cutoff.Add(-time.Hour), cutoff.Add(time.Hour)

		pruneJobRow(t, tx, "sent-old", &old, &old, 0)
		pruneJobRow(t, tx, "sent-recent", &recent, &recent, 0)
		pruneJobRow(t, tx, "gave-up-old", nil, &old, maxRetries+1)
		pruneJobRow(t, tx, "gave-up-recent", nil, &recent, maxRetries+1)
		pruneJobRow(t, tx, "still-retrying", nil, &old, maxRetries)
		pruneJobRow(t, tx, "never-tried", nil, nil, 0)
		pruneJobRow(t, tx, "soft-deleted", &old, &old, 0)
		if err := tx.Where("type = ?", "soft-deleted").Delete(&models.Job{}).Error; err != nil {
			t.Fatal(err)
		}

		n, err := deleteFinishedJobsBefore(tx, cutoff)
		if err != nil {
			t.Fatal(err)
		}
		if n != 3 {
			t.Errorf("deleted %d jobs, want 3", n)
		}

		// Unscoped: a row only marked deleted would still hold the message.
		var left []string
		tx.Unscoped().Model(&models.Job{}).Order("type").Pluck("type", &left)
		want := []string{"gave-up-recent", "never-tried", "sent-recent", "still-retrying"}
		if !slices.Equal(left, want) {
			t.Errorf("remaining = %v, want %v", left, want)
		}
	})
}
