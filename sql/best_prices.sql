-- The 30-day average and the best current price of every product, per store.
-- Recalculated by the scraper after each load:
--
--   SELECT products.refresh_best_prices('605');
--
-- The deals of a store:
--
--   SELECT * FROM products.best_price
--   WHERE place_id = '605' AND percent_below_average > 5
--   ORDER BY percent_below_average DESC;
--
-- The newest deals first: ORDER BY deal_since DESC NULLS LAST, percent_below_average DESC
--
-- Run as colruyt_data_database_owner on the colruyt_data database, after
-- schemas_products.sql.

CREATE TABLE products.average_price (
    place_id                text NOT NULL REFERENCES scraper.store,
    product_id              text NOT NULL REFERENCES products.product,
    average_30_days         numeric NOT NULL,       -- of basic_price, without quantity prices and promotions
    calculated_at           timestamptz NOT NULL,
    PRIMARY KEY (place_id, product_id)
);

-- One row for every product with a price in the store's latest scrape.
CREATE TABLE products.best_price (
    place_id                text NOT NULL REFERENCES scraper.store,
    product_id              text NOT NULL REFERENCES products.product,
    best_price              numeric NOT NULL,       -- per piece, or per kilo for weight articles
    min_quantity            numeric,                -- to buy for this price; null: no minimum
    unit                    text,                   -- of min_quantity: S (pieces), K (kilos)
    valid_until             date,                   -- last day of the promotion; null: no end date
    percent_below_average   numeric NOT NULL,       -- negative: more expensive than the average
    calculated_at           timestamptz NOT NULL,
    deal_since              timestamptz,            -- scrape that made it a deal, or a deal at least 5% cheaper; null: no deal, or unknown
    PRIMARY KEY (place_id, product_id)
);

CREATE FUNCTION products.refresh_best_prices(store_place_id text) RETURNS void
LANGUAGE plpgsql AS $$
DECLARE
    latest_scrape timestamptz;
BEGIN
    -- Refreshes wait for each other. Reading the tables stays possible.
    LOCK TABLE products.average_price, products.best_price IN SHARE ROW EXCLUSIVE MODE;

    SELECT max(scraped_at) INTO latest_scrape
    FROM products.price
    WHERE place_id = store_place_id;
    IF latest_scrape IS NULL THEN
        RAISE EXCEPTION 'no prices for store %', store_place_id;
    END IF;

    DELETE FROM products.average_price WHERE place_id = store_place_id;
    INSERT INTO products.average_price (place_id, product_id, average_30_days, calculated_at)
    SELECT store_place_id, product_id, round(avg(basic_price), 3), now()
    FROM products.price
    WHERE place_id = store_place_id
      AND scraped_at > latest_scrape - interval '30 days'
    GROUP BY product_id;

    WITH base_price AS (
        SELECT product_id, basic_price AS price, NULL::numeric AS min_quantity, NULL AS unit
        FROM products.price
        WHERE place_id = store_place_id AND scraped_at = latest_scrape
        UNION ALL
        SELECT price.product_id, price.quantity_price, price.quantity_price_quantity,
               CASE WHEN product.is_weight_article THEN 'K' ELSE 'S' END
        FROM products.price
        JOIN products.product ON product.id = price.product_id
        WHERE price.place_id = store_place_id AND price.scraped_at = latest_scrape
          AND price.quantity_price IS NOT NULL
    ),
    discount AS (
        SELECT link.product_id, benefit.discount_percentage, promotion.end_date,
               CASE benefit.unit WHEN 'G' THEN benefit.min_quantity / 1000 ELSE benefit.min_quantity END AS min_quantity,
               CASE benefit.unit WHEN 'G' THEN 'K' ELSE benefit.unit END AS unit
        FROM products.promotion_product link
        JOIN products.promotion ON promotion.id = link.promotion_id
        JOIN products.promotion_benefit benefit ON benefit.promotion_id = link.promotion_id
        WHERE link.place_id = store_place_id AND link.last_seen_at = latest_scrape
          AND benefit.discount_percentage > 0
          AND benefit.discount_percentage < 100  -- sometimes listed by Colruyt, would make the product free
    ),
    possible_price AS (
        SELECT product_id, price, min_quantity, unit, NULL::date AS valid_until
        FROM base_price
        UNION ALL
        -- Colruyt applies a promotion on top of the quantity price
        SELECT base.product_id, base.price * (1 - discount.discount_percentage / 100),
               greatest(base.min_quantity, discount.min_quantity), discount.unit, discount.end_date
        FROM base_price base
        JOIN discount ON discount.product_id = base.product_id
                     AND (base.unit IS NULL OR base.unit = discount.unit)
    ),
    lowest_price AS (
        SELECT DISTINCT ON (product_id) *
        FROM possible_price
        ORDER BY product_id, price, min_quantity NULLS FIRST
    )
    INSERT INTO products.best_price (place_id, product_id, best_price, min_quantity, unit, valid_until,
                                     percent_below_average, calculated_at, deal_since)
    SELECT store_place_id, l.product_id, round(l.price, 3), trim_scale(l.min_quantity), l.unit, l.valid_until,
           p.percent_below_average, now(), CASE WHEN p.percent_below_average > 5 THEN latest_scrape END
    FROM lowest_price l
    JOIN products.average_price a ON a.place_id = store_place_id AND a.product_id = l.product_id
    CROSS JOIN LATERAL (SELECT round((1 - l.price / a.average_30_days) * 100, 1) AS percent_below_average) p
    ON CONFLICT (place_id, product_id) DO UPDATE SET
        best_price            = EXCLUDED.best_price,
        min_quantity          = EXCLUDED.min_quantity,
        unit                  = EXCLUDED.unit,
        valid_until           = EXCLUDED.valid_until,
        percent_below_average = EXCLUDED.percent_below_average,
        calculated_at         = EXCLUDED.calculated_at,
        deal_since            = CASE
            WHEN EXCLUDED.percent_below_average <= 5 THEN NULL
            WHEN EXCLUDED.best_price <= best_price.best_price * 0.95 THEN EXCLUDED.deal_since
            WHEN EXCLUDED.best_price < best_price.best_price
                 AND best_price.percent_below_average <= 5 THEN EXCLUDED.deal_since
            ELSE best_price.deal_since
        END;

    -- no longer sold in this store
    DELETE FROM products.best_price WHERE place_id = store_place_id AND calculated_at < now();

    -- Without this, queries are very slow right after the first load of a new store: Postgres
    -- doesn't know yet that it has thousands of products.
    ANALYZE products.average_price, products.best_price;
END;
$$;

GRANT SELECT ON products.average_price, products.best_price TO colruyt_data_reader;
GRANT SELECT, INSERT, UPDATE, DELETE, MAINTAIN ON products.average_price, products.best_price TO colruyt_data_writer;  -- MAINTAIN: for ANALYZE

-- Postgres lets everyone run a new function by default.
REVOKE EXECUTE ON FUNCTION products.refresh_best_prices(text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION products.refresh_best_prices(text) TO colruyt_data_writer;
