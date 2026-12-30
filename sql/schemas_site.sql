-- Settings and user data of the site (colruyt-price-history).
--
-- Run as colruyt_data_database_owner on the colruyt_data database, after the other
-- schema files.

CREATE SCHEMA site;

-- The default privileges from setup.sql also give the writer (the scraper) access to every new
-- schema and table. Without USAGE on the schema it can't reach any table in it, now or later.
REVOKE ALL ON SCHEMA site FROM colruyt_data_writer;
GRANT USAGE ON SCHEMA site TO colruyt_data_reader;

-- The site reads everything, and changes its own schema.
GRANT USAGE ON SCHEMA products, scraper, site TO colruyt_data_site;
GRANT SELECT ON ALL TABLES IN SCHEMA products, scraper TO colruyt_data_site;
ALTER DEFAULT PRIVILEGES IN SCHEMA products, scraper
    GRANT SELECT ON TABLES TO colruyt_data_site;
ALTER DEFAULT PRIVILEGES IN SCHEMA site
    GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO colruyt_data_site;

-- For its admin section: change stores and schedules, and start an execution by hand.
GRANT UPDATE (name, enabled, street, postal_code, city, latitude, longitude, notes)
    ON scraper.store TO colruyt_data_site;
GRANT INSERT (place_id, cron, timezone, enabled), UPDATE (cron, timezone, enabled), DELETE
    ON scraper.schedule TO colruyt_data_site;
GRANT INSERT (place_id, trigger, status, started_at) ON scraper.execution TO colruyt_data_site;

-- How the site shows a store. No row: the default of every column.
CREATE TABLE site.store_settings (
    place_id     text PRIMARY KEY REFERENCES scraper.store ON DELETE CASCADE,
    show_on_map  boolean NOT NULL DEFAULT false,    -- true: large pin with its name, false: small dot
    display_name text                               -- null: the name in scraper.store
);
REVOKE ALL ON site.store_settings FROM colruyt_data_writer;
GRANT SELECT ON site.store_settings TO colruyt_data_reader;

-- The stores that are scraped now.
INSERT INTO site.store_settings (place_id, show_on_map)
SELECT place_id, true FROM scraper.store WHERE enabled;

-- A user who has logged in. Created when the first thing about them is saved.
CREATE TABLE site.user (
    id                        bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    external_auth_provider_id text NOT NULL UNIQUE,     -- the ID of the user at Clerk
    selected_place_id         text REFERENCES scraper.store ON DELETE SET NULL,
    created_at                timestamptz NOT NULL DEFAULT now()
);

-- The favourite products of a user.
CREATE TABLE site.favourite (
    user_id    bigint NOT NULL REFERENCES site.user ON DELETE CASCADE,
    product_id text NOT NULL REFERENCES products.product,
    added_at   timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, product_id)
);
