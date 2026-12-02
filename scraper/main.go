package main

import (
	scraper "scraper/pkg"
	filestore "shared/pkg/file-store"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load(".env")
	if err != nil {
		panic(err)
	}
	if err := filestore.InitFileStore(); err != nil {
		panic(err)
	}
	scraper.InitVariables()
	scraper.LoadCookies()
	scraper.Scrape()
}
