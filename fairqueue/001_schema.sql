-- Multi-tenant queue: FIFO vs round robin.
-- All queue logic lives in the queries in worker.go; this file is just the tables.
-- main.go drops and recreates everything on every run.

DROP TABLE IF EXISTS job;
DROP TABLE IF EXISTS tenant;
DROP TYPE IF EXISTS job_status;

CREATE TYPE job_status AS ENUM ('pending', 'running', 'done');

CREATE TABLE tenant (
    id             int         PRIMARY KEY,
    name           text        NOT NULL,
    -- Round robin: the tenant served longest ago goes next.
    last_served_at timestamptz NOT NULL DEFAULT '-infinity'
);

CREATE TABLE job (
    id          bigint      GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    tenant_id   int         NOT NULL REFERENCES tenant (id),
    status      job_status  NOT NULL DEFAULT 'pending',
    created_at  timestamptz NOT NULL DEFAULT clock_timestamp(),
    started_at  timestamptz,
    finished_at timestamptz
);

CREATE INDEX job_pending_by_tenant ON job (tenant_id, id) WHERE status = 'pending';

CREATE INDEX job_pending ON job (id) WHERE status = 'pending';