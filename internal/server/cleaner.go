package server

import (
	"context"
	"log"
	"time"

	"github.com/Weizl-bc/easy-devops/internal/store"
)

type CleanupResult struct {
	LogsRemoved       int   `json:"logs_removed"`
	LogsFreedBytes    int64 `json:"logs_freed_bytes"`
	ArtifactsRemoved  int   `json:"artifacts_removed"`
	ArtifactsFreed    int64 `json:"artifacts_freed_bytes"`
}

func RunCleanup(st *store.Store, ls *store.LogStore) CleanupResult {
	settings, err := st.GetSystemSettings()
	if err != nil {
		return CleanupResult{}
	}
	lr, lf := ls.Cleanup(settings.LogRetentionDays, settings.LogMaxMB)
	ar, af := st.CleanupArtifacts(settings.ArtifactMaxMB)
	if lr > 0 || ar > 0 {
		log.Printf("[cleaner] removed %d log dirs (%d bytes), %d artifacts (%d bytes)", lr, lf, ar, af)
	}
	return CleanupResult{
		LogsRemoved:      lr,
		LogsFreedBytes:   lf,
		ArtifactsRemoved: ar,
		ArtifactsFreed:   af,
	}
}

func StartCleanerLoop(ctx context.Context, st *store.Store, ls *store.LogStore) {
	go func() {
		// Initial delayed cleanup
		select {
		case <-ctx.Done():
			return
		case <-time.After(1 * time.Minute):
			RunCleanup(st, ls)
		}
		ticker := time.NewTicker(1 * time.Hour)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				RunCleanup(st, ls)
			}
		}
	}()
}
