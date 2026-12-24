package etl

import (
	"fmt"
	"time"

	"github.com/BelgianNoise/colruyt-products-scraper/internal/models"
)

type RawProducts struct {
	PlaceID   string
	ScrapedAt time.Time
	Products  []models.Product
}

type CleanProducts struct {
	Products []models.CleanProduct
	Prices   []models.CleanPrice
}

type ProductsETL struct{}

func (e *ProductsETL) Name() string { return "products" }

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
