package workers

import (
	"context"
	"log"
	"time"
)

func processEmails() {
	log.Println("processing emails...")
	time.Sleep(50 * time.Millisecond)
}

// StartEmailWorker matches the chapter background worker example.
func StartEmailWorker(ctx context.Context) {
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			default:
				processEmails()
				// Brief pause so the chapter's default-select pattern
				// does not busy-spin the CPU in the demo.
				time.Sleep(200 * time.Millisecond)
			}
		}
	}()
}
