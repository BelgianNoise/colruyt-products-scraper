package scraper

import "github.com/BelgianNoise/colruyt-products-scraper/internal/models"

type APIResponse struct {
	ProductsFound     int              `json:"productsFound"`
	ProductsReturned  int              `json:"productsReturned"`
	ProductsAvailable int              `json:"productsAvailable"`
	Products          []models.Product `json:"products"`
}
