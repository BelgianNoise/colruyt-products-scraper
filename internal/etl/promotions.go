package etl

import (
	"fmt"
	"slices"
	"time"

	"github.com/BelgianNoise/colruyt-products-scraper/internal/models"
)

type RawPromotions struct {
	PlaceID    string
	ScrapedAt  time.Time
	Products   []models.Product
	Promotions []models.Promotion
}

type CleanPromotions struct {
	PlaceID    string
	ScrapedAt  time.Time
	Promotions []*models.CleanPromotion
}

type PromotionsETL struct{}

func (e *PromotionsETL) Name() string { return "promotions" }

type promotionKey struct {
	id        string
	startDate string
}

func (e *PromotionsETL) Transform(raw RawPromotions) (CleanPromotions, error) {
	details := make(map[promotionKey]models.Promotion, len(raw.Promotions))
	for _, p := range raw.Promotions {
		details[promotionKey{p.PromotionID, p.PublicationStartDate}] = p
	}

	clean := CleanPromotions{PlaceID: raw.PlaceID, ScrapedAt: raw.ScrapedAt}
	added := map[promotionKey]*models.CleanPromotion{}
	for _, product := range raw.Products {
		for _, productPromotion := range product.Promotion {
			parsed, err := models.NewCleanPromotion(productPromotion)
			if err != nil {
				return CleanPromotions{}, fmt.Errorf("product %s: %w", product.ProductID, err)
			}
			key := promotionKey{parsed.ColruytID, parsed.StartDate.Format(time.DateOnly)}
			promotion, ok := added[key]
			if !ok {
				promotion = &parsed
				if d, ok := details[key]; ok {
					promotion.AddDetails(d)
				}
				added[key] = promotion
				clean.Promotions = append(clean.Promotions, promotion)
			}
			if product.IsAvailable && !slices.Contains(promotion.ProductIDs, product.ProductID) {
				promotion.ProductIDs = append(promotion.ProductIDs, product.ProductID)
			}
		}
	}
	return clean, nil
}
