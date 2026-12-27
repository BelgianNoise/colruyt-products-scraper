package util

import (
	"github.com/BelgianNoise/colruyt-products-scraper/internal/models"
	filestore "github.com/BelgianNoise/colruyt-products-scraper/internal/shared/file-store"
)

// PromotionFileName returns "<promotion ID>_<start date>.json". The ID alone is
// not unique: Colruyt reuses it for later promotions.
func PromotionFileName(promo models.Promotion) string {
	return promo.PromotionID + "_" + promo.PublicationStartDate + ".json"
}

func SavePromotionsToFileStore(placeID string, promotions []models.Promotion) error {
	store := filestore.GetS3FileStore()
	for _, promo := range promotions {
		if err := store.PutJSON(StoreKey(PromotionsFolder, placeID, PromotionFileName(promo)), promo); err != nil {
			return err
		}
	}
	return nil
}
