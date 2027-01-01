-- Products, prices and promotions, for every scraped store.
--
--   product ──< price             one price per store per scrape
--   product ──< promotion_product >── promotion ──< promotion_benefit
--
-- Run as colruyt_data_database_owner on the colruyt_data database, after
-- schemas_orchestrator.sql (the store table lives there).

CREATE EXTENSION pg_trgm SCHEMA public;
CREATE EXTENSION unaccent SCHEMA public;

CREATE SCHEMA products;

-- Text the way it is searched: lowercase, without accents and apostrophes
-- ("CÔTE D'OR" becomes "cote dor"). Used for the products and for what is typed.
CREATE FUNCTION products.searchable(value text) RETURNS text
LANGUAGE sql IMMUTABLE STRICT PARALLEL SAFE
RETURN lower(public.unaccent('public.unaccent', translate(value, '''’', '')));

-- Product data is the same in every store, so there is one row per product.
-- Updated at most once a day, by the first store scraped that day.
CREATE TABLE products.product (
    id                                  text PRIMARY KEY,       -- Colruyt product ID, e.g. '423415'
    name                                text NOT NULL,
    long_name                           text NOT NULL,          -- brand + name + content
    short_name                          text NOT NULL,
    content                             text NOT NULL,          -- e.g. '1,5L'
    full_image                          text NOT NULL,
    square_image                        text NOT NULL,
    thumbnail                           text NOT NULL,
    commercial_article_number           text NOT NULL,
    technical_article_number            text NOT NULL,
    alcohol_volume                      text NOT NULL,
    country_of_origin                   text NOT NULL,
    fic_code                            text NOT NULL,
    is_biffe                            boolean NOT NULL,
    is_bio                              boolean NOT NULL,
    is_exclusively_sold_in_luxembourg   boolean NOT NULL,
    is_new                              boolean NOT NULL,
    is_private_label                    boolean NOT NULL,
    is_weight_article                   boolean NOT NULL,
    order_unit                          text NOT NULL,
    recent_quantity_of_stock_units      text NOT NULL,
    weightconversion_factor             text NOT NULL,
    brand                               text NOT NULL,
    business_domain                     text NOT NULL,
    seo_brand                           text NOT NULL,
    top_category_id                     text NOT NULL,
    top_category_name                   text NOT NULL,
    first_seen_at                       timestamptz NOT NULL,
    last_scraped_at                     timestamptz NOT NULL,   -- scrape this row was last updated from
    last_scraped_place_id               text NOT NULL REFERENCES scraper.store,
    search_text                         text NOT NULL GENERATED ALWAYS AS (  -- with the first part of the category, so "wijn" finds every wine
        products.searchable(brand || ' ' || name || ' ' || content || ' ' || split_part(top_category_name, '/', 1))
    ) STORED
);

-- The price of a product in a store at one scrape. A product the store doesn't
-- sell has no row; a day without a scrape has no rows at all.
CREATE TABLE products.price (
    product_id                  text NOT NULL REFERENCES products.product,
    place_id                    text NOT NULL REFERENCES scraper.store,
    scraped_at                  timestamptz NOT NULL,
    basic_price                 numeric NOT NULL,
    quantity_price              numeric,            -- null: none (or unknown: not scraped before December 2023)
    quantity_price_quantity     numeric,            -- pieces needed for quantity_price
    is_red_price                boolean NOT NULL,
    measurement_unit            text NOT NULL,      -- K, L, S (piece), D (dose), M
    measurement_unit_price      numeric,            -- null: unknown (non-food before 22 November 2023)
    recommended_quantity        numeric,
    walk_route_number           integer,            -- place on the route along the shelves; only comparable within one scrape of one store. null: unknown
    PRIMARY KEY (product_id, place_id, scraped_at)  -- also serves the price history of a product
);
CREATE INDEX price_place_scraped_idx ON products.price (place_id, scraped_at);

-- A promotion, the same in every store that has it. Colruyt reuses its IDs for
-- later promotions, so only the ID together with the start date is unique.
CREATE TABLE products.promotion (
    id                          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    colruyt_id                  text NOT NULL,      -- e.g. '100625COLR'
    start_date                  date NOT NULL,
    end_date                    date NOT NULL,      -- can be extended while the promotion runs
    -- details, null if they could not be scraped:
    commercial_promotion_id     text,               -- e.g. '100625'
    kind                        text,               -- promo_place, promo_generic
    type                        text,               -- 0 (no discount), 3, 4, 7
    max_times                   integer,
    UNIQUE (colruyt_id, start_date)
);

-- The discount tiers of a promotion, e.g. 15% from 2 pieces, 25% from 3 pieces.
CREATE TABLE products.promotion_benefit (
    promotion_id                bigint NOT NULL REFERENCES products.promotion ON DELETE CASCADE,
    unit                        text NOT NULL,      -- S (pieces), G (grams)
    min_quantity                numeric NOT NULL,
    discount_percentage         numeric NOT NULL,
    PRIMARY KEY (promotion_id, unit, min_quantity)
);

-- Which products are in a promotion, per store.
CREATE TABLE products.promotion_product (
    promotion_id                bigint NOT NULL REFERENCES products.promotion ON DELETE CASCADE,
    product_id                  text NOT NULL REFERENCES products.product,
    place_id                    text NOT NULL REFERENCES scraper.store,
    first_seen_at               timestamptz NOT NULL,
    last_seen_at                timestamptz NOT NULL,   -- active if this is the store's latest scrape
    PRIMARY KEY (promotion_id, product_id, place_id)
);
CREATE INDEX promotion_product_product_idx ON products.promotion_product (product_id, place_id);

-- One row per product photo that is saved in the bucket (cps process-images).
CREATE TABLE products.image (
    source_url                  text PRIMARY KEY,       -- product.square_image; another photo has another URL
    original_key                text,                   -- 'images/original/3942453.jpg'; null: the photo no longer exists
    cutout_key                  text,                   -- 'images/cutout/3942453.webp', without the white background
    processed_at                timestamptz NOT NULL DEFAULT now()
);

GRANT USAGE ON SCHEMA products TO colruyt_data_reader, colruyt_data_writer;
GRANT SELECT ON ALL TABLES IN SCHEMA products TO colruyt_data_reader;
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA products TO colruyt_data_writer;
