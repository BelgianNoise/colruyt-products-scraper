package shared

import (
	"path"
	"strings"
	"time"
)

const productsFileNameLayout = "2006-01-02-15-04-05"

func GenerateProductsFileName(t time.Time) string {
	return t.UTC().Format(productsFileNameLayout) + ".json"
}

func GenerateProductsFileNameForNow() string {
	return GenerateProductsFileName(time.Now())
}

func ParseProductsFileName(name string) (time.Time, error) {
	return time.Parse(productsFileNameLayout, strings.TrimSuffix(path.Base(name), ".json"))
}
