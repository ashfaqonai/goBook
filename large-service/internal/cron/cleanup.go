package cron

import (
	"context"
	"log"
	"time"
)

func cleanup() {
	log.Println("running cleanup job...")
}

// StartCleanupJob matches the chapter scheduled job example.
func StartCleanupJob(ctx context.Context) {
	ticker := time.NewTicker(24 * time.Hour)

	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				cleanup()
			case <-ctx.Done():
				return
			}
		}
	}()
}

// StartCleanupJobFast is the same pattern with a short interval for demos/tests.
func StartCleanupJobFast(ctx context.Context, every time.Duration) {
	ticker := time.NewTicker(every)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				cleanup()
			case <-ctx.Done():
				return
			}
		}
	}()
}
