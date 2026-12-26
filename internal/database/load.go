package database

import (
	"context"
	"fmt"
	"time"

	"github.com/BelgianNoise/colruyt-products-scraper/internal/models"
	"github.com/jackc/pgx/v5"
)

type LoadTx struct {
	tx pgx.Tx
}

// InLoadTransaction makes a second load wait until the first one is done. Stores
// share products and promotions, so loading them at once would deadlock.
func (o *OrchestratorDB) InLoadTransaction(ctx context.Context, fn func(tx *LoadTx) error) error {
	return pgx.BeginFunc(ctx, o.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `
			LOCK TABLE products.product, products.promotion
			IN SHARE ROW EXCLUSIVE MODE`); err != nil {
			return fmt.Errorf("wait for other loads: %w", err)
		}
		return fn(&LoadTx{tx})
	})
}

// UpsertProducts updates a product once a day: the data is the same in every
// store, so only the first scrape of a day overwrites it.
func (l *LoadTx) UpsertProducts(ctx context.Context, products []models.CleanProduct) error {
	return insertRows(ctx, l.tx, "products.product", products, func(columns []string) string {
		return upsertExcept("id", "first_seen_at")(columns) + `
			WHERE (EXCLUDED.last_scraped_at AT TIME ZONE 'UTC')::date
			    > (product.last_scraped_at AT TIME ZONE 'UTC')::date`
	})
}

func (l *LoadTx) SetProductsFirstSeenAt(ctx context.Context, productIDs []string, seenAt time.Time) error {
	_, err := l.tx.Exec(ctx, `
		UPDATE products.product
		SET first_seen_at = $2
		WHERE id = ANY($1) AND first_seen_at > $2`, productIDs, seenAt)
	if err != nil {
		return fmt.Errorf("set products first seen at: %w", err)
	}
	return nil
}

func (l *LoadTx) InsertPrices(ctx context.Context, prices []models.CleanPrice) error {
	return insertRows(ctx, l.tx, "products.price", prices, doNothing)
}

// UpsertPromotion returns the generated id of the promotion. Known details are
// kept when they could not be scraped this time.
func (l *LoadTx) UpsertPromotion(ctx context.Context, promotion models.CleanPromotion) (promotionID int64, err error) {
	err = l.tx.QueryRow(ctx, `
		INSERT INTO products.promotion (colruyt_id, start_date, end_date, commercial_promotion_id, kind, type, max_times)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (colruyt_id, start_date) DO UPDATE SET
			end_date                = GREATEST(promotion.end_date, EXCLUDED.end_date),
			commercial_promotion_id = COALESCE(EXCLUDED.commercial_promotion_id, promotion.commercial_promotion_id),
			kind                    = COALESCE(EXCLUDED.kind, promotion.kind),
			type                    = COALESCE(EXCLUDED.type, promotion.type),
			max_times               = COALESCE(EXCLUDED.max_times, promotion.max_times)
		RETURNING id`,
		promotion.ColruytID, promotion.StartDate, promotion.EndDate,
		promotion.CommercialPromotionID, promotion.Kind, promotion.Type, promotion.MaxTimes,
	).Scan(&promotionID)
	if err != nil {
		return 0, fmt.Errorf("upsert promotion %s: %w", promotion.ColruytID, err)
	}
	return promotionID, nil
}

// ReplacePromotionBenefits deletes the old discount tiers first, so a tier that
// Colruyt removed doesn't stay behind.
func (l *LoadTx) ReplacePromotionBenefits(ctx context.Context, promotionID int64, benefits []models.CleanPromotionBenefit) error {
	if _, err := l.tx.Exec(ctx, `DELETE FROM products.promotion_benefit WHERE promotion_id = $1`, promotionID); err != nil {
		return fmt.Errorf("delete promotion benefits: %w", err)
	}
	rows := make([]models.CleanPromotionBenefit, len(benefits))
	for i, benefit := range benefits {
		benefit.PromotionID = promotionID
		rows[i] = benefit
	}
	return insertRows(ctx, l.tx, "products.promotion_benefit", rows, nil)
}

// UpsertPromotionProducts links products to a promotion in one store. For a link
// that already exists, it only widens the period in which it was seen.
func (l *LoadTx) UpsertPromotionProducts(ctx context.Context, promotionID int64, productIDs []string, placeID string, seenAt time.Time) error {
	rows := make([]models.CleanPromotionProduct, len(productIDs))
	for i, productID := range productIDs {
		rows[i] = models.CleanPromotionProduct{
			PromotionID: promotionID,
			ProductID:   productID,
			PlaceID:     placeID,
			FirstSeenAt: seenAt,
			LastSeenAt:  seenAt,
		}
	}
	return insertRows(ctx, l.tx, "products.promotion_product", rows, onConflict(`
		(promotion_id, product_id, place_id) DO UPDATE SET
			first_seen_at = LEAST(promotion_product.first_seen_at, EXCLUDED.first_seen_at),
			last_seen_at  = GREATEST(promotion_product.last_seen_at, EXCLUDED.last_seen_at)`))
}
