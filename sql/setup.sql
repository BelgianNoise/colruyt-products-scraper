
-- 1. Database and owner.
CREATE ROLE colruyt_data_database_owner LOGIN PASSWORD '<own strong password>';
CREATE DATABASE colruyt_data OWNER colruyt_data_database_owner;
REVOKE CONNECT ON DATABASE colruyt_data FROM PUBLIC;

-- 2. Reader (read only), writer (read + change data, no schema changes) and the site
--    (its access is in schemas_site.sql).
CREATE ROLE colruyt_data_reader LOGIN PASSWORD '<own strong password>';
CREATE ROLE colruyt_data_writer LOGIN PASSWORD '<own strong password>';
CREATE ROLE colruyt_data_site LOGIN PASSWORD '<own strong password>';
GRANT CONNECT ON DATABASE colruyt_data TO colruyt_data_reader, colruyt_data_writer, colruyt_data_site;

-- 3. Connect to the colruyt_data database (still as postgres) for the rest.
--    Default privileges: everything the owner creates from now on gets these grants.
ALTER DEFAULT PRIVILEGES FOR ROLE colruyt_data_database_owner
    GRANT USAGE ON SCHEMAS TO colruyt_data_reader, colruyt_data_writer;
ALTER DEFAULT PRIVILEGES FOR ROLE colruyt_data_database_owner
    GRANT SELECT ON TABLES TO colruyt_data_reader;
ALTER DEFAULT PRIVILEGES FOR ROLE colruyt_data_database_owner
    GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO colruyt_data_writer;
ALTER DEFAULT PRIVILEGES FOR ROLE colruyt_data_database_owner
    GRANT USAGE, SELECT ON SEQUENCES TO colruyt_data_writer;  -- serial / identity inserts

-- The public schema already exists (owned by the database owner), so grant it directly.
GRANT USAGE ON SCHEMA public TO colruyt_data_reader, colruyt_data_writer;
