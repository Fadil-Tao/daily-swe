package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const popFIFO = `
UPDATE job
SET status = 'running', started_at = clock_timestamp()
WHERE id = (
    SELECT id
    FROM job
    WHERE status = 'pending'
    ORDER BY id
    LIMIT 1
    FOR UPDATE SKIP LOCKED
)
RETURNING id`


const popRoundRobin = `
WITH next_tenant AS (
    SELECT t.id
    FROM tenant t
    WHERE EXISTS (
        SELECT 1 FROM job j
        WHERE j.tenant_id = t.id AND j.status = 'pending'
    )
    ORDER BY t.last_served_at, t.id
    LIMIT 1
    FOR UPDATE OF t SKIP LOCKED
),
next_job AS (
    SELECT j.id
    FROM job j
    WHERE j.tenant_id = (SELECT id FROM next_tenant)
      AND j.status = 'pending'
    ORDER BY j.id
    LIMIT 1
    FOR UPDATE SKIP LOCKED
),
served AS (
    UPDATE tenant
    SET last_served_at = clock_timestamp()
    WHERE id = (SELECT id FROM next_tenant)
      AND EXISTS (SELECT 1 FROM next_job)
)
UPDATE job
SET status = 'running', started_at = clock_timestamp()
WHERE id = (SELECT id FROM next_job)
RETURNING id`

const completeJob = `
UPDATE job
SET status = 'done', finished_at = clock_timestamp()
WHERE id = $1`

type PostgresQueue struct {
	pool   *pgxpool.Pool
	popSQL string
}

func NewPostgresQueue(pool *pgxpool.Pool, strategy string) (*PostgresQueue, error) {
	switch strategy {
	case "fifo":
		return &PostgresQueue{pool: pool, popSQL: popFIFO}, nil
	case "roundrobin":
		return &PostgresQueue{pool: pool, popSQL: popRoundRobin}, nil
	}
	return nil, fmt.Errorf("unknown strategy %q (use fifo or roundrobin)", strategy)
}

func (q *PostgresQueue) Pop(ctx context.Context) (jobID int64, ok bool, err error) {
	err = q.pool.QueryRow(ctx, q.popSQL).Scan(&jobID)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	return jobID, true, nil
}

func (q *PostgresQueue) Complete(ctx context.Context, jobID int64) error {
	_, err := q.pool.Exec(ctx, completeJob, jobID)
	return err
}

