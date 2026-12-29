package pipeline

import (
	"context"
	"errors"
	"fmt"
	"runtime/debug"

	"github.com/BelgianNoise/colruyt-products-scraper/internal/database"
	"github.com/BelgianNoise/colruyt-products-scraper/internal/etl"
	"github.com/BelgianNoise/colruyt-products-scraper/internal/jobs/scraper"
	"github.com/BelgianNoise/colruyt-products-scraper/internal/models"
	util "github.com/BelgianNoise/colruyt-products-scraper/internal/shared/file-store/util"
)

func Run(ctx context.Context, db *database.OrchestratorDB, placeID string) (stats models.ExecutionStats, err error) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("panic: %v\n%s", r, debug.Stack())
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	s := scraper.New(placeID, scraper.ConfigFromEnv())

	products, cleanProducts, productsErr := etl.Run(ctx, &etl.ProductsETL{DB: db, PlaceID: placeID, Scraper: s})
	if etl.ExtractFailed(productsErr) {
		return executionStats(s, products, cleanProducts, etl.RawPromotions{}), productsErr
	}

	// also when the products could not be loaded, so the promotions are saved to storage
	promotions, _, promotionsErr := etl.Run(ctx, &etl.PromotionsETL{DB: db, Products: products, Scraper: s})
	stats = executionStats(s, products, cleanProducts, promotions)
	if err := errors.Join(productsErr, promotionsErr); err != nil {
		return stats, err
	}

	if db == nil {
		return stats, nil
	}
	return stats, db.RefreshBestPrices(ctx, placeID)
}

func executionStats(s *scraper.Scraper, products etl.RawProducts, cleanProducts etl.CleanProducts, promotions etl.RawPromotions) models.ExecutionStats {
	requests := s.Stats()
	stats := models.ExecutionStats{
		Products:       int64Ptr(int64(len(products.Products))),
		Prices:         int64Ptr(int64(len(cleanProducts.Prices))),
		Promotions:     int64Ptr(int64(len(promotions.Promotions))),
		Requests:       &requests.Requests,
		FailedRequests: &requests.FailedRequests,
		CookieReloads:  &requests.CookieReloads,
		BandwidthBytes: &requests.BandwidthBytes,
	}
	if products.DumpName != "" {
		key := util.StoreKey(util.ProductsFolder, products.PlaceID, products.DumpName)
		stats.OutputKey = &key
	}
	return stats
}

func int64Ptr(v int64) *int64 { return &v }
