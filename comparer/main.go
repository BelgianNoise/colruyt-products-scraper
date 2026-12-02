package main

import (
	internal "comparer/internal"
	"errors"
	"fmt"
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
	fmt.Printf("==========      Comparing      ============\n")
	file, errCompare := internal.CompareTodayToPrevious(placeID)
	if errCompare != nil {
		panic(errCompare)
	}
	fmt.Printf("======      Compareing done! File location: %q     ======\n", file)
}
