package scraper

import (
	"fmt"

	shared "github.com/BelgianNoise/colruyt-products-scraper/internal/shared"
	util "github.com/BelgianNoise/colruyt-products-scraper/internal/shared/file-store/util"
)

type Result struct {
	Products   int
	Promotions int
	StorageKey string // storage key of the products dump, e.g. products/605/2026-12-04-08-00-00.json
	Stats      Stats
}

func (s *Scraper) Scrape() (result Result, err error) {
	defer func() { result.Stats = s.Stats() }()

	s.LoadCookies()

	fmt.Println("Place ID:", s.placeID)
	fmt.Println("==========     Scraping...     ==========")

	products, err := s.GetAllProducts()
	if err != nil {
		return result, fmt.Errorf("get products: %w", err)
	}
	result.Products = len(products)

	fmt.Println("==========     Scraping done!     ==========")
	fmt.Printf("Amount of products retrieved: %d\n", len(products))
	fmt.Println("==========     Saving products to storage ...     ==========")
	fileName := shared.GenerateProductsFileNameForNow()
	if err := util.SaveProductsToFileStore(s.placeID, products, fileName); err != nil {
		return result, fmt.Errorf("save products: %w", err)
	}
	result.StorageKey = util.StoreKey(util.ProductsFolder, s.placeID, fileName)
	fmt.Println("==========     Products saved to storage!     ==========")
	fmt.Println("==========     Scraping promotion data...     ==========")
	promos, err := s.GetAllPromotions(products)
	if err != nil {
		return result, fmt.Errorf("get promotions: %w", err)
	}
	result.Promotions = len(promos)
	fmt.Println("==========     Scraping promotion data done!    ==========")
	fmt.Println("==========     Saving promotion data to storage ...     ==========")
	if err := util.SavePromotionsToFileStore(s.placeID, promos); err != nil {
		return result, fmt.Errorf("save promotions: %w", err)
	}
	fmt.Println("==========     Promotion data saved to storage!     ==========")
	return result, nil
}
