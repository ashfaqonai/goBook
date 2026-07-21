package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"large-service/internal/cron"
	"large-service/internal/workers"
	"large-service/pkg/queue"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	conn, err := queue.ConnectQueue("amqp://guest:guest@localhost:5672/")
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()
	log.Println("queue connected:", conn.URL)

	workers.StartEmailWorker(ctx)
	cron.StartCleanupJobFast(ctx, 2*time.Second)

	log.Println("worker running; press Ctrl+C to stop")
	<-ctx.Done()
	log.Println("shutting down")
}
