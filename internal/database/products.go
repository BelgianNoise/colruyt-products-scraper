package database

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/BelgianNoise/colruyt-products-scraper/internal/models"
)

type productRow struct {
	ID                            string `db:"id"`
	Name                          string `db:"name"`
	LongName                      string `db:"long_name"`
	ShortName                     string `db:"short_name"`
	Content                       string `db:"content"`
	FullImage                     string `db:"full_image"`
	SquareImage                   string `db:"square_image"`
	Thumbnail                     string `db:"thumbnail"`
	CommercialArticleNumber       string `db:"commercial_article_number"`
	TechnicalArticleNumber        string `db:"technical_article_number"`
	AlcoholVolume                 string `db:"alcohol_volume"`
	CountryOfOrigin               string `db:"country_of_origin"`
	FicCode                       string `db:"fic_code"`
	IsBiffe                       bool   `db:"is_biffe"`
	IsBio                         bool   `db:"is_bio"`
	IsExclusivelySoldInLuxembourg bool   `db:"is_exclusively_sold_in_luxembourg"`
	IsNew                         bool   `db:"is_new"`
	IsPrivateLabel                bool   `db:"is_private_label"`
	IsWeightArticle               bool   `db:"is_weight_article"`
	OrderUnit                     string `db:"order_unit"`
	RecentQuantityOfStockUnits    string `db:"recent_quantity_of_stock_units"`
	WeightconversionFactor        string `db:"weightconversion_factor"`
	Brand                         string `db:"brand"`
	BusinessDomain                string `db:"business_domain"`
	IsAvailable                   bool   `db:"is_available"`
	SeoBrand                      string `db:"seo_brand"`
	TopCategoryID                 string `db:"top_category_id"`
	TopCategoryName               string `db:"top_category_name"`
	WalkRouteSequenceNumber       int    `db:"walk_route_sequence_number"`
}

type priceRow struct {
	ProductID             string    `db:"product_id"`
	BasicPrice            float64   `db:"basic_price"`
	QuantityPrice         float64   `db:"quantity_price"`
	QuantityPriceQuantity string    `db:"quantity_price_quantity"`
	IsRedPrice            bool      `db:"is_red_price"`
	InPromo               bool      `db:"in_promo"`
	InPreConditionPromo   bool      `db:"in_pre_condition_promo"`
	IsPriceAvailable      bool      `db:"is_price_available"`
	MeasurementUnit       string    `db:"measurement_unit"`
	MeasurementUnitPrice  float64   `db:"measurement_unit_price"`
	RecommendedQuantity   string    `db:"recommended_quantity"`
	Time                  time.Time `db:"time"`
	Promotion             string    `db:"promotion"`   // "<promotionId>_<start>_<end>,..."
	PromoCodes            string    `db:"promo_codes"` // "<techPromoId>,..."
}

type promotionRow struct {
	PromotionID           string `db:"promotion_id"`
	ActiveStartDate       string `db:"active_start_date"`
	ActiveEndDate         string `db:"active_end_date"`
	Benefit               string `db:"benefit"`         // "30_2_S,50_3_S"
	LinkedProducts        string `db:"linked_products"` // technical article numbers, comma separated
	CommercialPromotionID string `db:"commercial_promotion_id"`
	FolderID              string `db:"folder_id"`
	MaxTimes              string `db:"max_times"`    // strings, like the old literals: the
	Personalised          string `db:"personalised"` // live columns are text, not integer/boolean
	PromotionKind         string `db:"promotion_kind"`
	PromotionType         string `db:"promotion_type"`
	PublicationStartDate  string `db:"publication_start_date"`
	PublicationEndDate    string `db:"publication_end_date"`
}

func (p *ProductsDB) UpsertProducts(ctx context.Context, products []models.Product) error {
	rows := make([]productRow, len(products))
	for i, product := range products {
		rows[i] = toProductRow(product)
	}
	return insertRows(ctx, p.pool, "products.product", rows, upsert("id"))
}

func (p *ProductsDB) InsertPrices(ctx context.Context, products []models.Product, scrapedAt time.Time) error {
	rows := make([]priceRow, len(products))
	for i, product := range products {
		rows[i] = toPriceRow(product, scrapedAt)
	}
	return insertRows(ctx, p.pool, "products.price", rows, doNothing)
}

// UpsertPromotions inserts promotions, or updates them when they already exist.
// Why we upsert: https://github.com/BelgianNoise/colruyt-products-scraper/issues/15
func (p *ProductsDB) UpsertPromotions(ctx context.Context, promotions []models.Promotion) error {
	rows := make([]promotionRow, len(promotions))
	for i, promotion := range promotions {
		rows[i] = toPromotionRow(promotion)
	}
	return insertRows(ctx, p.pool, "products.promotion", rows, upsert("promotion_id"))
}

func toProductRow(p models.Product) productRow {
	return productRow{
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
		IsAvailable:                   p.IsAvailable,
		SeoBrand:                      p.SeoBrand,
		TopCategoryID:                 p.TopCategoryId,
		TopCategoryName:               p.TopCategoryName,
		WalkRouteSequenceNumber:       p.WalkRouteSequenceNumber,
	}
}

func toPriceRow(p models.Product, scrapedAt time.Time) priceRow {
	promos := make([]string, 0, len(p.Promotion))
	codes := make([]string, 0, len(p.Promotion))
	for _, promo := range p.Promotion {
		promos = append(promos, fmt.Sprintf("%s_%s_%s", promo.ID, promo.PublicationStartDate, promo.PublicationEndDate))
		codes = append(codes, promo.TechPromoID)
	}
	return priceRow{
		ProductID:             p.ProductID,
		BasicPrice:            price(p.Price.BasicPrice),
		QuantityPrice:         price(p.Price.QuantityPrice),
		QuantityPriceQuantity: p.Price.QuantityPriceQuantity,
		IsRedPrice:            p.Price.IsRedPrice,
		InPromo:               p.InPromo,
		InPreConditionPromo:   p.InPreConditionPromo,
		IsPriceAvailable:      p.IsPriceAvailable,
		MeasurementUnit:       p.Price.MeasurementUnit,
		MeasurementUnitPrice:  price(p.Price.MeasurementUnitPrice),
		RecommendedQuantity:   p.Price.RecommendedQuantity,
		Time:                  scrapedAt.UTC().Truncate(time.Second),
		Promotion:             strings.Join(promos, ","),
		PromoCodes:            strings.Join(codes, ","),
	}
}

func toPromotionRow(p models.Promotion) promotionRow {
	benefits := make([]string, 0, len(p.Benefit))
	for _, b := range p.Benefit {
		benefits = append(benefits, fmt.Sprintf("%v_%v_%v", b.BenefitPercentage, b.MinLimit, b.LimitUnit))
	}
	linked := make([]string, 0, len(p.LinkedProducts))
	for _, id := range p.LinkedProducts {
		linked = append(linked, strconv.FormatInt(id, 10))
	}
	return promotionRow{
		PromotionID:           p.PromotionID,
		ActiveStartDate:       p.ActiveStartDate,
		ActiveEndDate:         p.ActiveEndDate,
		Benefit:               strings.Join(benefits, ","),
		LinkedProducts:        strings.Join(linked, ","),
		CommercialPromotionID: p.CommercialPromotionID,
		FolderID:              p.FolderID,
		MaxTimes:              strconv.FormatInt(p.MaxTimes, 10),
		Personalised:          strconv.FormatBool(p.Personalised),
		PromotionKind:         p.PromotionKind,
		PromotionType:         p.PromotionType,
		PublicationStartDate:  p.PublicationStartDate,
		PublicationEndDate:    p.PublicationEndDate,
	}
}

func price(f float32) float64 {
	v, _ := strconv.ParseFloat(fmt.Sprintf("%f", f), 64)
	return v
}
