package util

import (
	"github.com/BelgianNoise/colruyt-products-scraper/internal/models"
	filestore "github.com/BelgianNoise/colruyt-products-scraper/internal/shared/file-store"
	"maps"
	"slices"
	"time"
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

// GetPromotionsFromFileStore returns the promotions saved after since. When there
// are several files for one promotion ID, only the last saved one is returned.
func GetPromotionsFromFileStore(placeID string, since time.Time) ([]models.Promotion, error) {
	store := filestore.GetS3FileStore()
	files, err := store.List(StoreFolder(PromotionsFolder, placeID))
	if err != nil {
		return nil, err
	}
	// oldest first, so the last saved file of an ID wins
	slices.SortFunc(files, func(a, b filestore.FileInfo) int {
		return a.LastModified.Compare(b.LastModified)
	})
	latest := map[string]models.Promotion{}
	for _, f := range files {
		if !f.LastModified.After(since) {
			continue
		}
		promotion, err := filestore.GetJSON[models.Promotion](f.Key)
		if err != nil {
			return nil, err
		}
		latest[promotion.PromotionID] = promotion
	}
	return slices.Collect(maps.Values(latest)), nil
}
