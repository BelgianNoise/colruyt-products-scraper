package models

import (
	"fmt"
	"time"

	"github.com/BelgianNoise/colruyt-products-scraper/internal/shared/numbers"
)

type CleanPromotion struct {
	ColruytID             string    `db:"colruyt_id"`
	StartDate             time.Time `db:"start_date"`
	EndDate               time.Time `db:"end_date"`
	CommercialPromotionID *string   `db:"commercial_promotion_id"`
	Kind                  *string   `db:"kind"`
	Type                  *string   `db:"type"`
	MaxTimes              *int64    `db:"max_times"`

	Benefits   []CleanPromotionBenefit
	ProductIDs []string
}

type CleanPromotionBenefit struct {
	PromotionID        int64   `db:"promotion_id"` // set when the promotion is saved
	Unit               string  `db:"unit"`
	MinQuantity        int     `db:"min_quantity"`
	DiscountPercentage float64 `db:"discount_percentage"`
}

type CleanPromotionProduct struct {
	PromotionID int64     `db:"promotion_id"`
	ProductID   string    `db:"product_id"`
	PlaceID     string    `db:"place_id"`
	FirstSeenAt time.Time `db:"first_seen_at"`
	LastSeenAt  time.Time `db:"last_seen_at"`
}

const productPromotionDateLayout = "02-01-2006"

func NewCleanPromotion(p ProductPromotion) (CleanPromotion, error) {
	id := p.TechPromoID
	if id == "" {
		id = p.ID + "COLR" // field is sometimes missing, but always seems to follow this format
	}
	start, err := time.Parse(productPromotionDateLayout, p.PublicationStartDate)
	if err != nil {
		return CleanPromotion{}, fmt.Errorf("promotion %s: start date: %w", id, err)
	}
	end, err := time.Parse(productPromotionDateLayout, p.PublicationEndDate)
	if err != nil {
		return CleanPromotion{}, fmt.Errorf("promotion %s: end date: %w", id, err)
	}
	return CleanPromotion{ColruytID: id, StartDate: start, EndDate: end}, nil
}

func (c *CleanPromotion) AddDetails(p Promotion) {
	c.CommercialPromotionID = &p.CommercialPromotionID
	c.Kind = &p.PromotionKind
	c.Type = &p.PromotionType
	c.MaxTimes = &p.MaxTimes
	for _, b := range p.Benefit {
		c.Benefits = append(c.Benefits, CleanPromotionBenefit{
			Unit:               b.LimitUnit,
			MinQuantity:        b.MinLimit,
			DiscountPercentage: numbers.Float32ToExactFloat64(b.BenefitPercentage),
		})
	}
}
