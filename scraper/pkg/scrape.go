package scraper

import (
	"fmt"
	shared "shared/pkg"
	util "shared/pkg/file-store/util"
)

func Scrape() {
	fmt.Println("==========     Scraping...     ==========")

	products, err := GetAllProducts()
	if err != nil {
		panic(err)
	}

	fmt.Println("==========     Scraping done!     ==========")
	fmt.Printf("Amount of products retrieved: %d\n", len(products))
	fmt.Println("==========     Saving products to storage ...     ==========")
	if err := util.SaveProductsToFileStore(products, shared.GenerateProductsFileNameForNow()); err != nil {
		panic(err)
	}
	fmt.Println("==========     Products saved to storage!     ==========")
	fmt.Println("==========     Scraping promotion data...     ==========")
	promos, err := GetAllPromotions(products)
	if err != nil {
		panic(err)
	}
	fmt.Println("==========     Scraping promotion data done!    ==========")
	fmt.Println("==========     Saving promotion data to storage ...     ==========")
	if err := util.SavePromotionsToFileStore(promos); err != nil {
		panic(err)
	}
	fmt.Println("==========     Promotion data saved to storage!     ==========")
}
