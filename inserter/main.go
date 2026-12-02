package main

import (
	"errors"
	"inserter/internal"
	"io/fs"
	shared "shared/pkg"
	filestore "shared/pkg/file-store"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(".env"); err != nil && !errors.Is(err, fs.ErrNotExist) {
		panic(err)
	}
	placeID := shared.ParsePlaceIDFlag()
	if err := filestore.InitFileStore(); err != nil {
		panic(err)
	}
	if err := internal.InsertLatestData(placeID); err != nil {
		panic(err)
	}
}
