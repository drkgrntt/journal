package database

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestRunBackupAlertsOnFailure(t *testing.T) {
	boom := errors.New("boom")
	cases := []struct {
		name                       string
		dumpErr, upErr, pruneErr   error
		wantAlerts                 []string
		wantUploaded, wantPruneRun bool
	}{
		{name: "success", wantUploaded: true, wantPruneRun: true},
		{name: "dump fails", dumpErr: boom, wantAlerts: []string{"database dump"}},
		{name: "upload fails", upErr: boom, wantAlerts: []string{"upload"}, wantUploaded: true},
		{name: "prune fails", pruneErr: boom, wantAlerts: []string{"removing old backups"}, wantUploaded: true, wantPruneRun: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "dump")
			if err := os.Mkdir(dir, 0o700); err != nil {
				t.Fatal(err)
			}
			var alerts []string
			var uploaded, pruned bool
			runBackup(
				func() (string, error) { return filepath.Join(dir, "x.sql"), tc.dumpErr },
				func(string) error { uploaded = true; return tc.upErr },
				func() error { pruned = true; return tc.pruneErr },
				func(stage string) { alerts = append(alerts, stage) },
			)
			if !slices.Equal(alerts, tc.wantAlerts) {
				t.Errorf("alerts = %v, want %v", alerts, tc.wantAlerts)
			}
			if uploaded != tc.wantUploaded || pruned != tc.wantPruneRun {
				t.Errorf("uploaded=%v pruned=%v", uploaded, pruned)
			}
			// The dump holds everyone's data, so it must not stay on disk.
			if _, err := os.Stat(dir); tc.dumpErr == nil && !os.IsNotExist(err) {
				t.Errorf("dump directory still exists")
			}
		})
	}
}
