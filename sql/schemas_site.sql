-- Settings and user data of the site (colruyt-price-history).
--
-- Run as colruyt_data_database_owner on the colruyt_data database, after
-- schemas_orchestrator.sql.

CREATE SCHEMA site;

-- The default privileges from setup.sql also give the writer (the scraper) access to every new
-- schema and table. Without USAGE on the schema it can't reach any table in it, now or later.
REVOKE ALL ON SCHEMA site FROM colruyt_data_writer;
GRANT USAGE ON SCHEMA site TO colruyt_data_reader;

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
