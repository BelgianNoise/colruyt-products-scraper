package inserter

import (
	"database/sql"
	"fmt"
	shared "github.com/BelgianNoise/colruyt-products-scraper/internal/shared"
	util "github.com/BelgianNoise/colruyt-products-scraper/internal/shared/file-store/util"
	"time"

	_ "github.com/lib/pq"
)

func InsertLatestData(placeID string) error {
	db, dbError := shared.CreateDBInstance()
	if dbError != nil {
		return dbError
	}
	defer db.Close()

	err := InsertProductsAndPrices(db, placeID)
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

func InsertProductsAndPrices(db *sql.DB, placeID string) error {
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

	productChunks := [][]shared.Product{}
	chunkSize := 1000
	for i := 0; i < len(products); i += chunkSize {
		end := i + chunkSize
		if end > len(products) {
			end = len(products)
		}
		productChunks = append(productChunks, products[i:end])
	}

	fmt.Println("Starting insertion of", len(products), "products and prices")
	time, err := shared.ParseProductsFileName(key)
	if err != nil {
		return err
	}

	for _, chunk := range productChunks {

		prodsQuery := GenerateInsertProductsQuery(chunk)
		fmt.Println(" - Inserting or updating", len(chunk), "products")
		rows, err := db.Query(prodsQuery)
		if err != nil {
			return err
		}
		rows.Close()

		pricesQuery := GenerateInsertPricesQuery(chunk, time)
		fmt.Println(" - Inserting or updating", len(chunk), "prices")
		rows, err = db.Query(pricesQuery)
		if err != nil {
			return err
		}
		rows.Close()

	}
	fmt.Println("Inserting products and prices done!")

	return nil
}

// Why we upsert ? : https://github.com/BelgianNoise/colruyt-products-scraper/issues/15
func UpsertPromotionData(db *sql.DB, placeID string) error {
	promotions, err := util.GetPromotionsFromFileStore(placeID, time.Now().Add(-48*time.Hour))
	if err != nil {
		return err
	}
	fmt.Println("Found", len(promotions), "promotions in storage to upsert")

	if len(promotions) == 0 {
		fmt.Println("No new promotions to upsert")
		return nil
	} else {
		fmt.Println("Upserting", len(promotions), "promotions")
		queryStr := GenerateInsertPromotionsQuery(promotions)
		_, err = db.Query(queryStr)
		if err != nil {
			return err
		}
	}

	return nil
}
