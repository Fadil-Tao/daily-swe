package main

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	noisyTenantID = 1
)

func lateTenantID(quietTenants int) int { return quietTenants + 2 }

const insertTenant = `INSERT INTO tenant (id, name) VALUES ($1, $2)`

const insertJobs = `
INSERT INTO job (tenant_id)
SELECT $1 FROM generate_series(1, $2::int)`

func seed(ctx context.Context, pool *pgxpool.Pool, noisyJobs, quietTenants, quietJobs int) error {
	if _, err := pool.Exec(ctx, insertTenant, noisyTenantID, "noisy"); err != nil {
		return fmt.Errorf("insert noisy tenant: %w", err)
	}
	for i := 0; i < quietTenants; i++ {
		id := noisyTenantID + 1 + i
		if _, err := pool.Exec(ctx, insertTenant, id, fmt.Sprintf("quiet-%d", i+1)); err != nil {
			return fmt.Errorf("insert quiet tenant: %w", err)
		}
	}
	if _, err := pool.Exec(ctx, insertTenant, lateTenantID(quietTenants), "late"); err != nil {
		return fmt.Errorf("insert late tenant: %w", err)
	}

	if _, err := pool.Exec(ctx, insertJobs, noisyTenantID, noisyJobs); err != nil {
		return fmt.Errorf("insert noisy jobs: %w", err)
	}
	for i := 0; i < quietTenants; i++ {
		if _, err := pool.Exec(ctx, insertJobs, noisyTenantID+1+i, quietJobs); err != nil {
			return fmt.Errorf("insert quiet jobs: %w", err)
		}
	}
	return nil
}

// seedLate queues the late tenant's jobs, after the run has started.
func seedLate(ctx context.Context, pool *pgxpool.Pool, quietTenants, lateJobs int) error {
	if _, err := pool.Exec(ctx, insertJobs, lateTenantID(quietTenants), lateJobs); err != nil {
		return fmt.Errorf("insert late jobs: %w", err)
	}
	return nil
}