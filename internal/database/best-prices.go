package database

import (
	"context"
	"fmt"
)

// RefreshBestPrices recalculates products.average_price and products.best_price
// of a store, see sql/best_prices.sql.
func (o *OrchestratorDB) RefreshBestPrices(ctx context.Context, placeID string) error {
	if _, err := o.pool.Exec(ctx, `SELECT products.refresh_best_prices($1)`, placeID); err != nil {
		return fmt.Errorf("refresh best prices: %w", err)
	}
	return nil
}
