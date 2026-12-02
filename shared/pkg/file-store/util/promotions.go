package util

import (
	filestore "shared/pkg/file-store"
	"time"

	shared "shared/pkg"
)

func SavePromotionsToFileStore(placeID string, promotions []shared.Promotion) error {
	store := filestore.GetS3FileStore()
	for _, promo := range promotions {
		if err := store.PutJSON(StoreKey(PromotionsFolder, placeID, promo.PromotionID+".json"), promo); err != nil {
			return err
		}
	}
	return nil
}

func GetPromotionsFromFileStore(placeID string, since time.Time) ([]shared.Promotion, error) {
	store := filestore.GetS3FileStore()
	files, err := store.List(StoreFolder(PromotionsFolder, placeID))
	if err != nil {
		return nil, err
	}
	var promotions []shared.Promotion
	for _, f := range files {
		if !f.LastModified.After(since) {
			continue
		}
		promotion, err := filestore.GetJSON[shared.Promotion](f.Key)
		if err != nil {
			return nil, err
		}
		promotions = append(promotions, promotion)
	}
	return promotions, nil
}
