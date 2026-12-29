package models

import (
	"fmt"
	"time"

	"github.com/BelgianNoise/colruyt-products-scraper/internal/shared/numbers"
)

type CleanProduct struct {
	ID                            string    `db:"id"`
	Name                          string    `db:"name"`
	LongName                      string    `db:"long_name"`
	ShortName                     string    `db:"short_name"`
	Content                       string    `db:"content"`
	FullImage                     string    `db:"full_image"`
	SquareImage                   string    `db:"square_image"`
	Thumbnail                     string    `db:"thumbnail"`
	CommercialArticleNumber       string    `db:"commercial_article_number"`
	TechnicalArticleNumber        string    `db:"technical_article_number"`
	AlcoholVolume                 string    `db:"alcohol_volume"`
	CountryOfOrigin               string    `db:"country_of_origin"`
	FicCode                       string    `db:"fic_code"`
	IsBiffe                       bool      `db:"is_biffe"`
	IsBio                         bool      `db:"is_bio"`
	IsExclusivelySoldInLuxembourg bool      `db:"is_exclusively_sold_in_luxembourg"`
	IsNew                         bool      `db:"is_new"`
	IsPrivateLabel                bool      `db:"is_private_label"`
	IsWeightArticle               bool      `db:"is_weight_article"`
	OrderUnit                     string    `db:"order_unit"`
	RecentQuantityOfStockUnits    string    `db:"recent_quantity_of_stock_units"`
	WeightconversionFactor        string    `db:"weightconversion_factor"`
	Brand                         string    `db:"brand"`
	BusinessDomain                string    `db:"business_domain"`
	SeoBrand                      string    `db:"seo_brand"`
	TopCategoryID                 string    `db:"top_category_id"`
	TopCategoryName               string    `db:"top_category_name"`
	FirstSeenAt                   time.Time `db:"first_seen_at"`
	LastScrapedAt                 time.Time `db:"last_scraped_at"`
	LastScrapedPlaceID            string    `db:"last_scraped_place_id"`
}

func NewCleanProduct(p Product, placeID string, scrapedAt time.Time) CleanProduct {
	return CleanProduct{
		ID:                            p.ProductID,
		Name:                          p.Name,
		LongName:                      p.LongName,
		ShortName:                     p.ShortName,
		Content:                       p.Content,
		FullImage:                     p.FullImage,
		SquareImage:                   p.SquareImage,
		Thumbnail:                     p.ThumbNail,
		CommercialArticleNumber:       p.CommercialArticleNumber,
		TechnicalArticleNumber:        p.TechnicalArticleNumber,
		AlcoholVolume:                 p.AlcoholVolume,
		CountryOfOrigin:               p.CountryOfOrigin,
		FicCode:                       p.FicCode,
		IsBiffe:                       p.IsBiffe,
		IsBio:                         p.IsBio,
		IsExclusivelySoldInLuxembourg: p.IsExclusivelySoldInLuxembourg,
		IsNew:                         p.IsNew,
		IsPrivateLabel:                p.IsPrivateLabel,
		IsWeightArticle:               p.IsWeightArticle,
		OrderUnit:                     p.OrderUnit,
		RecentQuantityOfStockUnits:    p.RecentQuanityOfStockUnits,
		WeightconversionFactor:        p.WeightconversionFactor,
		Brand:                         p.Brand,
		BusinessDomain:                p.BusinessDomain,
		SeoBrand:                      p.SeoBrand,
		TopCategoryID:                 p.TopCategoryId,
		TopCategoryName:               p.TopCategoryName,
		FirstSeenAt:                   scrapedAt,
		LastScrapedAt:                 scrapedAt,
		LastScrapedPlaceID:            placeID,
	}
}

type CleanPrice struct {
	ProductID             string    `db:"product_id"`
	PlaceID               string    `db:"place_id"`
	ScrapedAt             time.Time `db:"scraped_at"`
	BasicPrice            float64   `db:"basic_price"`
	QuantityPrice         *float64  `db:"quantity_price"`
	QuantityPriceQuantity *float64  `db:"quantity_price_quantity"`
	IsRedPrice            bool      `db:"is_red_price"`
	MeasurementUnit       string    `db:"measurement_unit"`
	MeasurementUnitPrice  *float64  `db:"measurement_unit_price"`
	RecommendedQuantity   *float64  `db:"recommended_quantity"`
	WalkRouteNumber       *int      `db:"walk_route_number"`
}

func NewCleanPrice(p Product, placeID string, scrapedAt time.Time) (CleanPrice, error) {
	quantity, err := numbers.ParseFloat64OrNilIfEmpty(p.Price.QuantityPriceQuantity)
	if err != nil {
		return CleanPrice{}, fmt.Errorf("quantityPriceQuantity: %w", err)
	}
	recommended, err := numbers.ParseFloat64OrNilIfEmpty(p.Price.RecommendedQuantity)
	if err != nil {
		return CleanPrice{}, fmt.Errorf("recommendedQuantity: %w", err)
	}
	return CleanPrice{
		ProductID:             p.ProductID,
		PlaceID:               placeID,
		ScrapedAt:             scrapedAt,
		BasicPrice:            numbers.Float32ToExactFloat64(p.Price.BasicPrice),
		QuantityPrice:         numbers.Float32ToExactFloat64OrNilIfZero(p.Price.QuantityPrice),
		QuantityPriceQuantity: quantity,
		IsRedPrice:            p.Price.IsRedPrice,
		MeasurementUnit:       p.Price.MeasurementUnit,
		MeasurementUnitPrice:  numbers.Float32ToExactFloat64OrNilIfZero(p.Price.MeasurementUnitPrice),
		RecommendedQuantity:   recommended,
		WalkRouteNumber:       numbers.IntOrNilIfZero(p.WalkRouteSequenceNumber),
	}, nil
}
