CREATE SCHEMA scraper;

-- Which stores are scraped, and how (replaces the lists in scheduler/wrangler.toml).
CREATE TABLE scraper.store (
    place_id    text PRIMARY KEY,                    -- Colruyt place ID, e.g. '605'
    name        text NOT NULL,                       -- e.g. 'Heverlee'
    mode        text NOT NULL CHECK (mode IN (
                    'scrape_only',                   -- scraper
                    'scrape_and_insert',             -- TODO
                    'scrape_and_basic_compare',      -- scraper → comparer (no database)
                    'scrape_and_advanced_compare'    -- scraper → comparer, inserter → pp
                )),
    enabled     boolean NOT NULL DEFAULT true,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now()
);

-- One row per job run (scraper, comparer, inserter, pp).
CREATE TABLE scraper.run (
    id              bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    place_id        text NOT NULL REFERENCES scraper.store,
    job             text NOT NULL CHECK (job IN ('scraper', 'comparer', 'inserter', 'pp')),
    github_run_id   bigint,                          -- link to the GitHub Actions run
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
CREATE INDEX run_place_started_idx ON scraper.run (place_id, started_at DESC);

-- Current stores.
INSERT INTO scraper.store (place_id, name, mode) VALUES
    ('605',  'Heverlee', 'scrape_and_advanced_compare'),
    ('3294', 'Genk',     'scrape_and_basic_compare');
