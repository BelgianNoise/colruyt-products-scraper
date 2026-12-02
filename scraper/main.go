package main

import (
	"errors"
	"io/fs"
	scraper "scraper/pkg"
	filestore "shared/pkg/file-store"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(".env"); err != nil && !errors.Is(err, fs.ErrNotExist) {
		panic(err)
	}
	if err := filestore.InitFileStore(); err != nil {
		panic(err)
	}
	scraper.InitVariables()
	scraper.LoadCookies()
	scraper.Scrape()
}
