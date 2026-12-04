package inserter

import (
	"context"
	"fmt"
	"time"

	"github.com/BelgianNoise/colruyt-products-scraper/internal/database"
	"github.com/BelgianNoise/colruyt-products-scraper/internal/models"
	shared "github.com/BelgianNoise/colruyt-products-scraper/internal/shared"
	util "github.com/BelgianNoise/colruyt-products-scraper/internal/shared/file-store/util"
)

func InsertLatestData(placeID string) error {
	db, err := database.OpenProductsDB(context.Background())
	if err != nil {
		return err
	}
	defer db.Close()

	err = InsertProductsAndPrices(db, placeID)
	if err != nil {
		return err
	}

	fmt.Println("Upserting promotions ...")
	err = UpsertPromotionData(db, placeID)
	if err != nil {
		return err
	}
	fmt.Println("Upserting promotions done!")
	return nil
}

func InsertProductsAndPrices(db *database.ProductsDB, placeID string) error {
	key, err := util.GetLatestProductsKey(placeID)
	if err != nil {
		return err
	}
	fmt.Println("==========      Inserting data from", key)
	products, err := util.GetProductsFromFileStore(placeID, key)
	if err != nil {
		return err
	}
	if len(products) == 0 {
		return nil
	}

	productChunks := [][]models.Product{}
	chunkSize := 1000
	for i := 0; i < len(products); i += chunkSize {
		end := i + chunkSize
		if end > len(products) {
			end = len(products)
		}
		productChunks = append(productChunks, products[i:end])
	}

	fmt.Println("Starting insertion of", len(products), "products and prices")
	scrapedAt, err := shared.ParseProductsFileName(key)
	if err != nil {
		return err
	}

	for _, chunk := range productChunks {
		fmt.Println(" - Inserting or updating", len(chunk), "products")
		if err := db.UpsertProducts(context.Background(), chunk); err != nil {
			return err
		}

		fmt.Println(" - Inserting or updating", len(chunk), "prices")
		if err := db.InsertPrices(context.Background(), chunk, scrapedAt); err != nil {
			return err
		}
	}
	fmt.Println("Inserting products and prices done!")

	return nil
}

func UpsertPromotionData(db *database.ProductsDB, placeID string) error {
	promotions, err := util.GetPromotionsFromFileStore(placeID, time.Now().Add(-48*time.Hour))
	if err != nil {
		return err
	}
	fmt.Println("Found", len(promotions), "promotions in storage to upsert")

	if len(promotions) == 0 {
		fmt.Println("No new promotions to upsert")
		return nil
	}
	fmt.Println("Upserting", len(promotions), "promotions")
	return db.UpsertPromotions(context.Background(), promotions)
}
