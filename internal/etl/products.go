package etl

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/BelgianNoise/colruyt-products-scraper/internal/database"
	"github.com/BelgianNoise/colruyt-products-scraper/internal/jobs/scraper"
	"github.com/BelgianNoise/colruyt-products-scraper/internal/models"
	shared "github.com/BelgianNoise/colruyt-products-scraper/internal/shared"
	util "github.com/BelgianNoise/colruyt-products-scraper/internal/shared/file-store/util"
)

type RawProducts struct {
	PlaceID   string
	ScrapedAt time.Time
	DumpName  string
	Products  []models.Product
}

type CleanProducts struct {
	Products []models.CleanProduct
	Prices   []models.CleanPrice
}

type ProductsETL struct {
	DB      *database.OrchestratorDB
	PlaceID string
	Scraper *scraper.Scraper
}

func (e *ProductsETL) Name() string { return "products" }

func (e *ProductsETL) Extract(_ context.Context) (RawProducts, error) {
	e.Scraper.LoadCookies()
	products, err := e.Scraper.GetAllProducts()
	if err != nil {
		return RawProducts{}, fmt.Errorf("scrape: %w", err)
	}
	scrapedAt := time.Now().UTC().Truncate(time.Second)
	dumpName := shared.GenerateProductsFileName(scrapedAt)
	if err := util.SaveProductsToFileStore(e.PlaceID, products, dumpName); err != nil {
		return RawProducts{}, fmt.Errorf("save dump: %w", err)
	}
	return RawProducts{PlaceID: e.PlaceID, ScrapedAt: scrapedAt, DumpName: dumpName, Products: products}, nil
}

func (e *ProductsETL) Transform(raw RawProducts) (CleanProducts, error) {
	var clean CleanProducts
	seen := make(map[string]bool, len(raw.Products))
	for _, p := range raw.Products {
		if seen[p.ProductID] {
			continue // Products might occur twice, maybe, possibly :shrug:
		}
		seen[p.ProductID] = true
		clean.Products = append(clean.Products, models.NewCleanProduct(p, raw.PlaceID, raw.ScrapedAt))

		if !p.IsPriceAvailable || p.Price.BasicPrice == 0 {
			continue // Price is not available, the product doesnt seem to be available.
		}
		price, err := models.NewCleanPrice(p, raw.PlaceID, raw.ScrapedAt)
		if err != nil {
			return CleanProducts{}, fmt.Errorf("product %s: %w", p.ProductID, err)
		}
		clean.Prices = append(clean.Prices, price)
	}
	return clean, nil
}

func (e *ProductsETL) Load(ctx context.Context, data CleanProducts) error {
	if len(data.Products) == 0 {
		return errors.New("no products")
	}
	if e.DB == nil {
		fmt.Println("Not saving products: no database configured")
		return nil
	}
	return e.DB.InLoadTransaction(ctx, func(tx *database.LoadTx) error {
		fmt.Printf("Saving %d products and %d prices\n", len(data.Products), len(data.Prices))
		if err := tx.UpsertProducts(ctx, data.Products); err != nil {
			return err
		}
		productIDs := make([]string, len(data.Products))
		for i, p := range data.Products {
			productIDs[i] = p.ID
		}
		if err := tx.SetProductsFirstSeenAt(ctx, productIDs, data.Products[0].FirstSeenAt); err != nil {
			return err
		}
		return tx.InsertPrices(ctx, data.Prices)
	})
}
