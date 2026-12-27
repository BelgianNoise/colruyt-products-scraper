package etl

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/BelgianNoise/colruyt-products-scraper/internal/database"
	"github.com/BelgianNoise/colruyt-products-scraper/internal/jobs/scraper"
	"github.com/BelgianNoise/colruyt-products-scraper/internal/models"
	util "github.com/BelgianNoise/colruyt-products-scraper/internal/shared/file-store/util"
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
	Promotions []models.CleanPromotion
}

type PromotionsETL struct {
	DB       *database.OrchestratorDB
	Products RawProducts
	Scraper  *scraper.Scraper
}

func (e *PromotionsETL) Name() string { return "promotions" }

func (e *PromotionsETL) Extract(_ context.Context) (RawPromotions, error) {
	promotions, err := e.Scraper.GetAllPromotions(e.Products.Products)
	if err != nil {
		return RawPromotions{}, fmt.Errorf("scrape: %w", err)
	}
	if err := util.SavePromotionsToFileStore(e.Products.PlaceID, promotions); err != nil {
		return RawPromotions{}, fmt.Errorf("save promotions: %w", err)
	}
	return RawPromotions{
		PlaceID:    e.Products.PlaceID,
		ScrapedAt:  e.Products.ScrapedAt,
		Products:   e.Products.Products,
		Promotions: promotions,
	}, nil
}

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
	added := map[promotionKey]int{}
	for _, product := range raw.Products {
		for _, productPromotion := range product.Promotion {
			parsed, err := models.NewCleanPromotion(productPromotion)
			if err != nil {
				return CleanPromotions{}, fmt.Errorf("product %s: %w", product.ProductID, err)
			}
			key := promotionKey{parsed.ColruytID, parsed.StartDate.Format(time.DateOnly)}
			i, ok := added[key]
			if !ok {
				if d, ok := details[key]; ok {
					parsed.AddDetails(d)
				}
				i = len(clean.Promotions)
				added[key] = i
				clean.Promotions = append(clean.Promotions, parsed)
			}
			promotion := &clean.Promotions[i]
			if product.IsAvailable && !slices.Contains(promotion.ProductIDs, product.ProductID) {
				promotion.ProductIDs = append(promotion.ProductIDs, product.ProductID)
			}
		}
	}
	return clean, nil
}

func (e *PromotionsETL) Load(ctx context.Context, data CleanPromotions) error {
	if e.DB == nil {
		fmt.Println("Not saving promotions: no database configured")
		return nil
	}
	return e.DB.InLoadTransaction(ctx, func(tx *database.LoadTx) error {
		fmt.Printf("Saving %d promotions\n", len(data.Promotions))
		for _, promotion := range data.Promotions {
			promotionID, err := tx.UpsertPromotion(ctx, promotion)
			if err != nil {
				return err
			}
			if len(promotion.Benefits) > 0 { // empty when the details could not be scraped
				if err := tx.ReplacePromotionBenefits(ctx, promotionID, promotion.Benefits); err != nil {
					return err
				}
			}
			if err := tx.UpsertPromotionProducts(ctx, promotionID, promotion.ProductIDs, data.PlaceID, data.ScrapedAt); err != nil {
				return err
			}
		}
		return nil
	})
}
