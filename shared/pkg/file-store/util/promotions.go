package util

import (
	filestore "shared/pkg/file-store"
	"time"

	shared "shared/pkg"
)

const PromotionsFolder = "promotions/"

func SavePromotionsToFileStore(promotions []shared.Promotion) error {
	store := filestore.GetS3FileStore()
	for _, promo := range promotions {
		if err := store.PutJSON(PromotionsFolder+promo.PromotionID+".json", promo); err != nil {
			return err
		}
	}
	return nil
}

func GetPromotionsFromFileStore(since time.Time) ([]shared.Promotion, error) {
	store := filestore.GetS3FileStore()
	files, err := store.List(PromotionsFolder)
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
