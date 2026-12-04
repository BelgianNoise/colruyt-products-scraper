package scraper

import shared "github.com/BelgianNoise/colruyt-products-scraper/internal/shared"

type APIResponse struct {
	ProductsFound     int              `json:"productsFound"`
	ProductsReturned  int              `json:"productsReturned"`
	ProductsAvailable int              `json:"productsAvailable"`
	Products          []shared.Product `json:"products"`
}
