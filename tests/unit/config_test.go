package unit

import (
	"strings"
	"testing"

	"hypermedia/internal/config"
	"hypermedia/pkg/jobs"
	"hypermedia/pkg/logging"
	"hypermedia/pkg/run"
)

func TestConfigDefaultsFollowMode(t *testing.T) {
	t.Chdir(t.TempDir()) // no .env
	t.Setenv("APP_MODE", "prod")
	t.Setenv("JOBS_WORKERS", "7")

	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}

	if cfg.Log.Format != logging.FormatJSON || cfg.Log.Source {
		t.Errorf("prod should log JSON without source: %+v", cfg.Log)
	}

	if cfg.Jobs.Workers != 7 || cfg.Jobs.KeepDone != jobs.DefaultKeepDone {
		t.Errorf("jobs: %+v", cfg.Jobs)
	}

	if cfg.ShutdownTimeout != run.DefaultShutdownTimeout {
		t.Errorf("shutdown timeout: %v", cfg.ShutdownTimeout)
	}
}

func TestConfigReportsBadValues(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("APP_MODE", "staging")
	t.Setenv("JOBS_WORKERS", "many")

	_, err := config.Load()
	if err == nil || !strings.Contains(err.Error(), "APP_MODE") || !strings.Contains(err.Error(), "JOBS_WORKERS") {
		t.Fatalf("want both bad values reported, got %v", err)
	}
}
