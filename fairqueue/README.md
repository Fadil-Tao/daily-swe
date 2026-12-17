# fairqueue

A multi-tenant job queue on Postgres, comparing two ways to pick the next job:

- **fifo**: oldest job first. One noisy tenant can starve everyone else.
- **roundrobin**: the tenant served longest ago goes next, one job per turn.

Workers pop jobs with `FOR UPDATE SKIP LOCKED`, so many workers can run at once without picking the same job.

## Run the comparison

Start Postgres:

```
docker compose up -d
```

Run the test:

```
go test -v
```

Use another database with `DATABASE_URL`. The default is
`postgres://queue:queue@localhost:5432/queue?sslmode=disable`.

The test runs both strategies on the same workload:

- 1 noisy tenant queues 2000 jobs first
- 9 quiet tenants queue 50 jobs each
- 1 late tenant queues 5 jobs after 1 second
- 4 workers, 20ms per job

It prints one table per strategy and checks that round robin starts the late tenant's first job sooner than FIFO.

## Example result

| | fifo | roundrobin |
|---|---|---|
| late tenant, first job wait | 12.6s | 22ms |
| quiet tenants, all done | 11.4–13.6s | ~2.8s |
| noisy tenant, all done | 11.1s | 14.7s |

Round robin gives quiet tenants an equal share of the workers. The noisy tenant finishes later, since it no longer takes all the workers.

## Run the queue

```
go run . -strategy roundrobin -workers 4
```

Flags: `-strategy` (`fifo` or `roundrobin`), `-workers`, `-task-delay`, `-poll`. Stop with Ctrl+C.

## Files

- `001_schema.sql`: tables
- `query.go`: the pop queries for each strategy
- `worker.go`: worker loop
- `seed.go`: test data
- `queue_test.go`: the comparison
