package util

import (
	"errors"
	filestore "github.com/BelgianNoise/colruyt-products-scraper/internal/shared/file-store"
	"sort"
	"strings"

	shared "github.com/BelgianNoise/colruyt-products-scraper/internal/shared"
)

func SaveProductsToFileStore(placeID string, products []shared.Product, key string) error {
	return filestore.GetS3FileStore().PutJSON(StoreKey(ProductsFolder, placeID, key), products)
}

func GetProductsFromFileStore(placeID string, key string) ([]shared.Product, error) {
	return filestore.GetJSON[[]shared.Product](StoreKey(ProductsFolder, placeID, key))
}

func ListProductKeysNewestFirst(placeID string) ([]string, error) {
	folder := StoreFolder(ProductsFolder, placeID)
	files, err := filestore.GetS3FileStore().List(folder)
	if err != nil {
		return nil, err
	}
	keys := make([]string, 0, len(files))
	for _, f := range files {
		keys = append(keys, strings.TrimPrefix(f.Key, folder))
	}
	// Keys start with a sortable timestamp, so reverse order is newest first.
	sort.Sort(sort.Reverse(sort.StringSlice(keys)))
	return keys, nil
}

func GetLatestProductsKey(placeID string) (string, error) {
	keys, err := ListProductKeysNewestFirst(placeID)
	if err != nil {
		return "", err
	}
	if len(keys) == 0 {
		return "", errors.New("no product files found in storage for place " + placeID)
	}
	return keys[0], nil
}
