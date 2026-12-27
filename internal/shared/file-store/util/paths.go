package util

const (
	ProductsFolder   = "products"
	PromotionsFolder = "promotions"
)

func StoreKey(folder, placeID, name string) string {
	return folder + "/" + placeID + "/" + name
}
