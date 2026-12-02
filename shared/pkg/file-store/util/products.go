package util

import (
	"errors"
	filestore "shared/pkg/file-store"
	"sort"
	"strings"

	shared "shared/pkg"
)

const ProductsFolder = "products/"

func SaveProductsToFileStore(products []shared.Product, key string) error {
	return filestore.GetS3FileStore().PutJSON(ProductsFolder+key, products)
}

func GetProductsFromFileStore(key string) ([]shared.Product, error) {
	return filestore.GetJSON[[]shared.Product](ProductsFolder + key)
}

func ListProductKeysNewestFirst() ([]string, error) {
	files, err := filestore.GetS3FileStore().List(ProductsFolder)
	if err != nil {
		return nil, err
	}
	keys := make([]string, 0, len(files))
	for _, f := range files {
		keys = append(keys, strings.TrimPrefix(f.Key, ProductsFolder))
	}
	// Keys start with a sortable timestamp, so reverse order is newest first.
	sort.Sort(sort.Reverse(sort.StringSlice(keys)))
	return keys, nil
}

func GetLatestProductsKey() (string, error) {
	keys, err := ListProductKeysNewestFirst()
	if err != nil {
		return "", err
	}
	if len(keys) == 0 {
		return "", errors.New("no product files found in storage")
	}
	return keys[0], nil
}
