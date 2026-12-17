package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Matches docker-compose.yaml. Set DATABASE_URL to use a different database.
const defaultDatabaseURL = "postgres://queue:queue@localhost:5432/queue?sslmode=disable"

// main runs the queue: N workers popping jobs with the chosen strategy,
// until Ctrl+C. The FIFO vs round robin comparison is in queue_test.go.
func main() {
	strategy := flag.String("strategy", "roundrobin", "fifo or roundrobin")
	workers := flag.Int("workers", 4, "number of workers")
	taskDelay := flag.Duration("task-delay", 50*time.Millisecond, "how long each job takes (simulated work)")
	pollInterval := flag.Duration("poll", 10*time.Millisecond, "wait before retrying when there's nothing to pop")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	url := os.Getenv("DATABASE_URL")
	if url == "" {
		url = defaultDatabaseURL
	}
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	q, err := NewPostgresQueue(pool, *strategy)
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("running %d workers with %s, Ctrl+C to stop", *workers, *strategy)

	var wg sync.WaitGroup
	for i := 0; i < *workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			worker(ctx, q, *taskDelay, *pollInterval)
		}()
	}
	wg.Wait()
}