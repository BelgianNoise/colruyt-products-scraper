package main

import (
	"errors"
	"inserter/internal"
	"io/fs"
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
	if err := internal.InsertLatestData(); err != nil {
		panic(err)
	}
}
