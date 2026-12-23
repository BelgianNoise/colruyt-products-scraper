-- Orchestrator: stores, their schedules, executions (one trigger of a schedule)
-- and runs (one job within an execution).
--
--   store ──< schedule ──< execution ──< run
--
-- Run as colruyt_data_database_owner on the colruyt_data database (not as postgres),
-- so the default privileges from setup.sql give the reader and writer access.

CREATE SCHEMA scraper;

-- Keeps updated_at current on every UPDATE.
CREATE FUNCTION scraper.set_updated_at() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    NEW.updated_at := now();
    RETURN NEW;
END;
$$;

-- A Colruyt store. Only its details; what runs and when lives in schedule.
CREATE TABLE scraper.store (
    place_id    text PRIMARY KEY,                    -- Colruyt place ID, e.g. '605'
    name        text NOT NULL,                       -- e.g. 'Heverlee'
    enabled     boolean NOT NULL DEFAULT true,       -- false: none of its schedules run
    notes       text,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now()
);
CREATE TRIGGER store_set_updated_at BEFORE UPDATE ON scraper.store
    FOR EACH ROW EXECUTE FUNCTION scraper.set_updated_at();

-- What runs for a store, and when. A store can have several schedules.
CREATE TABLE scraper.schedule (
    id                  bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    place_id            text NOT NULL REFERENCES scraper.store ON DELETE CASCADE,
    mode                text NOT NULL CHECK (mode IN (
                            'scrape_only',                   -- scraper
                            'scrape_and_insert',             -- TODO: scraper → inserter
                            'scrape_and_basic_compare',      -- scraper → comparer (no database)
                            'scrape_and_advanced_compare'    -- scraper → comparer, inserter → pp
                        )),
    cron                text NOT NULL,                       -- 5-field cron expression, e.g. '0 8 * * *'
    timezone            text NOT NULL DEFAULT 'Europe/Brussels',  -- the cron is evaluated in this zone
    enabled             boolean NOT NULL DEFAULT true,
    last_triggered_at   timestamptz,                         -- set by the orchestrator; never trigger twice
    created_at          timestamptz NOT NULL DEFAULT now(),
    updated_at          timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX schedule_place_idx ON scraper.schedule (place_id);
CREATE TRIGGER schedule_set_updated_at BEFORE UPDATE ON scraper.schedule
    FOR EACH ROW EXECUTE FUNCTION scraper.set_updated_at();

-- One trigger of a schedule (or a manual start): the full set of jobs for a mode.
CREATE TABLE scraper.execution (
    id              bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    schedule_id     bigint REFERENCES scraper.schedule ON DELETE SET NULL,  -- null: manual start
    place_id        text NOT NULL REFERENCES scraper.store ON DELETE CASCADE,
    mode            text NOT NULL,                   -- copied from the schedule, so history stays correct
    trigger         text NOT NULL CHECK (trigger IN ('cron', 'manual')),
    queued_at       timestamptz NOT NULL DEFAULT now(),
    started_at      timestamptz DEFAULT now(),       -- null while queued
    finished_at     timestamptz,
    duration        interval GENERATED ALWAYS AS (finished_at - started_at) VIRTUAL,
    status          text NOT NULL DEFAULT 'running' CHECK (status IN ('queued', 'running', 'success', 'failed')),
    error           text
);
CREATE INDEX execution_place_started_idx ON scraper.execution (place_id, started_at DESC);
CREATE INDEX execution_schedule_started_idx ON scraper.execution (schedule_id, started_at DESC);
CREATE INDEX execution_queue_idx ON scraper.execution (queued_at, id) WHERE status = 'queued';
-- At most one queued or running execution per schedule.
CREATE UNIQUE INDEX execution_schedule_active_idx ON scraper.execution (schedule_id) WHERE status IN ('queued', 'running');

-- One job (scraper, comparer, inserter, pp) within an execution, with its statistics.
CREATE TABLE scraper.run (
    id              bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    execution_id    bigint REFERENCES scraper.execution ON DELETE CASCADE,  -- null: job started outside the orchestrator
    place_id        text NOT NULL REFERENCES scraper.store ON DELETE CASCADE,
    job             text NOT NULL CHECK (job IN ('scraper', 'comparer', 'inserter', 'pp')),
    started_at      timestamptz NOT NULL DEFAULT now(),
    finished_at     timestamptz,
    duration        interval GENERATED ALWAYS AS (finished_at - started_at) VIRTUAL,
    status          text NOT NULL DEFAULT 'running' CHECK (status IN ('running', 'success', 'failed')),
    error           text,
    -- statistics (null if not applicable to the job)
    products        integer,
    promotions      integer,
    requests        integer,
    failed_requests integer,
    cookie_reloads  integer,
    bandwidth_bytes bigint,
    output_key      text                             -- e.g. products/605/2026-12-04-08-00-00.json
);
CREATE INDEX run_execution_idx ON scraper.run (execution_id);
CREATE INDEX run_place_started_idx ON scraper.run (place_id, started_at DESC);

-- Current stores and their daily schedules (08:00 Brussels time).
INSERT INTO scraper.store (place_id, name) VALUES
    ('605',  'Heverlee'),
    ('3294', 'Genk');

INSERT INTO scraper.schedule (place_id, mode, cron) VALUES
    ('605',  'scrape_and_advanced_compare', '0 8 * * *'),
    ('3294', 'scrape_and_basic_compare',    '0 8 * * *');
