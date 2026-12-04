package database

import (
	"context"
	"fmt"
	"strconv"

	"github.com/BelgianNoise/colruyt-products-scraper/internal/models"
	"github.com/jackc/pgx/v5"
)

type prettigePrijsRow struct {
	ProductID             string // products.product.id is text
	LongName              string
	SquareImage           string
	BasicPrice            float64
	Benefit               string
	QuantityPrice         float64
	QuantityPriceQuantity string
	BestPrice             float64
	ThirtyDayAvg          float64
	Diff                  int
}

func (p *ProductsDB) GetPrettigePrijzen(ctx context.Context) ([]models.PrettigePrijs, error) {
	rows, err := p.pool.Query(ctx, prettigePrijzenQuery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []models.PrettigePrijs
	for rows.Next() {
		r, err := pgx.RowToStructByPos[prettigePrijsRow](rows)
		if err != nil {
			fmt.Println("lil issue over here: " + err.Error())
			continue
		}
		productID, err := strconv.Atoi(r.ProductID)
		if err != nil {
			fmt.Println("lil issue over here: " + err.Error())
			continue
		}
		results = append(results, models.PrettigePrijs{
			ProductID:             productID,
			LongName:              r.LongName,
			SquareImage:           r.SquareImage,
			BasicPrice:            r.BasicPrice,
			Benefit:               r.Benefit,
			QuantityPrice:         r.QuantityPrice,
			QuantityPriceQuantity: r.QuantityPriceQuantity,
			BestPrice:             r.BestPrice,
			ThirtyDayAvg:          r.ThirtyDayAvg,
			Diff:                  r.Diff,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return results, nil
}

const prettigePrijzenQuery = `
	SELECT computed_diff.*
	FROM (
		SELECT
			computed.*,
			((1 - (computed.best_price / computed.thirty_day_avg)) * 100)::int as diff
		FROM (
			SELECT DISTINCT
				pr.id,
				pr.long_name,
				pr.square_image,
				price.basic_price,
				COALESCE(promo.benefit, ''),
				price.quantity_price,
				price.quantity_price_quantity,
				(100 - (CASE
						WHEN promo.benefit IS NULL OR promo.benefit = '' -- 0%
						THEN 0::text
						WHEN SPLIT_PART(promo.benefit, ',', 2) != ''
						THEN SPLIT_PART(SPLIT_PART(promo.benefit, ',', 2), '_', 1)
						ELSE SPLIT_PART(promo.benefit, '_', 1)
					END)::numeric)
					* 0.01
					* (CASE WHEN price.quantity_price > 0
							THEN price.quantity_price
							ELSE price.basic_price
						END)
					as best_price,
				AVG(prices_for_avg.basic_price) as thirty_day_avg
			FROM
				products.product as pr
				INNER JOIN
				products.price as prices_for_avg
				ON pr.id = prices_for_avg.product_id
				INNER JOIN
				products.price as price
				ON pr.id = price.product_id
				LEFT JOIN
				products.promotion as promo
				ON promo.promotion_id = ANY(STRING_TO_ARRAY(price.promo_codes, ','))
			WHERE
				prices_for_avg.time > now() - interval '30 day'
				AND
				prices_for_avg.basic_price > 0
				AND
				pr.is_available = 'true'
				AND
				price.time > now() - interval '1 day'
				AND
				price.basic_price != 0
			GROUP BY
				pr.id,
				pr.square_image,
				pr.long_name,
				price.basic_price,
				promo.benefit,
				price.quantity_price,
				price.quantity_price_quantity
			HAVING
				AVG(prices_for_avg.basic_price) > 0
				AND
				(
					price.quantity_price != 0 -- quantity price
					OR
					promo.benefit IS NOT NULL -- active promotion
					OR
					price.basic_price < AVG(prices_for_avg.basic_price) * 0.97 -- normal price drop
				)
		) as computed
	) as computed_diff
	WHERE diff > 5
	ORDER BY diff DESC;
	`
