package util

import (
	"github.com/BelgianNoise/colruyt-products-scraper/internal/models"
	filestore "github.com/BelgianNoise/colruyt-products-scraper/internal/shared/file-store"
	"time"
)

func SavePromotionsToFileStore(placeID string, promotions []models.Promotion) error {
	store := filestore.GetS3FileStore()
	for _, promo := range promotions {
		if err := store.PutJSON(StoreKey(PromotionsFolder, placeID, promo.PromotionID+".json"), promo); err != nil {
			return err
		}
	}
	return nil
}

func GetPromotionsFromFileStore(placeID string, since time.Time) ([]models.Promotion, error) {
	store := filestore.GetS3FileStore()
	files, err := store.List(StoreFolder(PromotionsFolder, placeID))
	if err != nil {
		return nil, err
	}
	var promotions []models.Promotion
	for _, f := range files {
		if !f.LastModified.After(since) {
			continue
		}
		promotion, err := filestore.GetJSON[models.Promotion](f.Key)
		if err != nil {
			return nil, err
		}
		promotions = append(promotions, promotion)
	}
	return promotions, nil
}
