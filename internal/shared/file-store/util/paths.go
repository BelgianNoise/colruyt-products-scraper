package util

const (
	ProductsFolder       = "products"
	PromotionsFolder     = "promotions"
	ImageOriginalsFolder = "images/original"
	ImageCutoutsFolder   = "images/cutout"
)

func StoreKey(folder, placeID, name string) string {
	return folder + "/" + placeID + "/" + name
}
