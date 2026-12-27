package util

import (
	"github.com/BelgianNoise/colruyt-products-scraper/internal/models"
	filestore "github.com/BelgianNoise/colruyt-products-scraper/internal/shared/file-store"
)

func SaveProductsToFileStore(placeID string, products []models.Product, key string) error {
	return filestore.GetS3FileStore().PutJSON(StoreKey(ProductsFolder, placeID, key), products)
}
