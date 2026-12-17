package main

import (
	"context"
	_ "embed"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed 001_schema.sql
var schemaSQL string

const (
	testWorkers  = 4
	taskDelay    = 20 * time.Millisecond
	pollInterval = 10 * time.Millisecond

	noisyJobs    = 2000
	quietTenants = 9
	quietJobs    = 50
	lateJobs     = 5
	lateAfter    = 1 * time.Second
)

const resultsSQL = `
SELECT t.name,
       count(*),
       min(j.started_at)  - min(j.created_at),
       max(j.finished_at) - min(j.created_at)
FROM job j
JOIN tenant t ON t.id = j.tenant_id
GROUP BY t.id, t.name
ORDER BY t.id`

func TestFIFOvsRoundRobin(t *testing.T) {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		url = defaultDatabaseURL
	}
	pool, err := pgxpool.New(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err := pool.Ping(context.Background()); err != nil {
		t.Skipf("no database, skipping: %v", err)
	}

	fifoLateWait := run(t, pool, "fifo")
	rrLateWait := run(t, pool, "roundrobin")

	fmt.Printf("\n=== late tenant, first job wait ===\n")
	fmt.Printf("fifo       %12s\n", fifoLateWait.Round(time.Millisecond))
	fmt.Printf("roundrobin %12s\n", rrLateWait.Round(time.Millisecond))
	if rrLateWait > 0 {
		fmt.Printf("round robin starts it %.0fx sooner\n", float64(fifoLateWait)/float64(rrLateWait))
	}

	if rrLateWait >= fifoLateWait {
		t.Errorf("round robin should start the late tenant sooner than FIFO: roundrobin %s, fifo %s",
			rrLateWait, fifoLateWait)
	}
}

func run(t *testing.T, pool *pgxpool.Pool, strategy string) time.Duration {
	t.Helper()
	ctx := context.Background()

	q, err := NewPostgresQueue(pool, strategy)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := pool.Exec(ctx, schemaSQL); err != nil {
		t.Fatal(err)
	}
	if err := seed(ctx, pool, noisyJobs, quietTenants, quietJobs); err != nil {
		t.Fatal(err)
	}

	runCtx, stopWorkers := context.WithCancel(ctx)
	defer stopWorkers()
	var wg sync.WaitGroup
	for i := 0; i < testWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			worker(runCtx, q, taskDelay, pollInterval)
		}()
	}

	time.Sleep(lateAfter)
	if err := seedLate(ctx, pool, quietTenants, lateJobs); err != nil {
		t.Fatal(err)
	}

	for {
		var left int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM job WHERE status <> 'done'`).Scan(&left); err != nil {
			t.Fatal(err)
		}
		if left == 0 {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	stopWorkers()
	wg.Wait()

	rows, err := pool.Query(ctx, resultsSQL)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()

	fmt.Printf("\n=== %s ===\n", strategy)
	fmt.Printf("%-10s %6s %16s %16s\n", "tenant", "jobs", "first_job_wait", "all_done_after")
	var lateWait time.Duration
	for rows.Next() {
		var name string
		var jobs int
		var wait, done time.Duration
		if err := rows.Scan(&name, &jobs, &wait, &done); err != nil {
			t.Fatal(err)
		}
		fmt.Printf("%-10s %6d %16s %16s\n", name, jobs, wait.Round(time.Millisecond), done.Round(time.Millisecond))
		if name == "late" {
			lateWait = wait
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return lateWait
}
