package scraper

import (
	"fmt"
	shared "github.com/BelgianNoise/colruyt-products-scraper/internal/shared"
	util "github.com/BelgianNoise/colruyt-products-scraper/internal/shared/file-store/util"
)

func Scrape(placeID string) {
	fmt.Println("Place ID:", placeID)
	fmt.Println("==========     Scraping...     ==========")

	products, err := GetAllProducts(placeID)
	if err != nil {
		panic(err)
	}

	fmt.Println("==========     Scraping done!     ==========")
	fmt.Printf("Amount of products retrieved: %d\n", len(products))
	fmt.Println("==========     Saving products to storage ...     ==========")
	if err := util.SaveProductsToFileStore(placeID, products, shared.GenerateProductsFileNameForNow()); err != nil {
		panic(err)
	}
	fmt.Println("==========     Products saved to storage!     ==========")
	fmt.Println("==========     Scraping promotion data...     ==========")
	promos, err := GetAllPromotions(placeID, products)
	if err != nil {
		panic(err)
	}
	fmt.Println("==========     Scraping promotion data done!    ==========")
	fmt.Println("==========     Saving promotion data to storage ...     ==========")
	if err := util.SavePromotionsToFileStore(placeID, promos); err != nil {
		panic(err)
	}
	fmt.Println("==========     Promotion data saved to storage!     ==========")
}
