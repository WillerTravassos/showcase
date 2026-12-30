-- The source of truth (ADR 0005). Rows are never updated or deleted.
CREATE TABLE event (
    aggregate_id text NOT NULL,
    -- Position in the aggregate's history, from 1. The primary key rejects a concurrent
    -- change, which would use the same version.
    version bigint NOT NULL CHECK (version > 0),
    type text NOT NULL,
    payload jsonb NOT NULL,
    occurred_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (aggregate_id, version)
);

-- Projection: the current state of each clinic, derived from its events.
CREATE TABLE clinic (
    id text PRIMARY KEY,
    version bigint NOT NULL,
    state jsonb NOT NULL
);
