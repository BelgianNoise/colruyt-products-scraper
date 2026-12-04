package main

import (
	"fmt"
	scraper "github.com/BelgianNoise/colruyt-products-scraper/internal/jobs/scraper"
	shared "github.com/BelgianNoise/colruyt-products-scraper/internal/shared"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load(".env")
	if err != nil {
		panic(err)
	}
	placeID := shared.ParsePlaceIDFlag()
	s := scraper.New(placeID, scraper.ConfigFromEnv())
	s.LoadCookies()

	products, err := s.GetAllProductsWithParams(30.0, 2, 250, false)
	if err != nil {
		panic(err)
	}

	for _, product := range products {
		if len(product.Promotion) > 0 {
			println(product.Promotion[0].TechPromoID)
		}
	}
	promotions, err := s.GetAllPromotions(products)
	if err != nil {
		panic(err)
	}
	println(len(promotions))
	fmt.Printf("%v", promotions[0])
}
