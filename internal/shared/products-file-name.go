package shared

import "time"

const productsFileNameLayout = "2006-01-02-15-04-05"

func GenerateProductsFileName(t time.Time) string {
	return t.UTC().Format(productsFileNameLayout) + ".json"
}
