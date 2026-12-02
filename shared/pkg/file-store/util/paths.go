package util

const (
	ProductsFolder         = "products"
	PromotionsFolder       = "promotions"
	PriceChangesFolder     = "price-changes"
	DrastischeDalersFolder = "drastische-dalers"
	SterksteStijgersFolder = "sterkste-stijgers"
	PrettigePrijzenFolder  = "prettige-prijzen"
)

func StoreFolder(folder, placeID string) string {
	return folder + "/" + placeID + "/"
}

func StoreKey(folder, placeID, name string) string {
	return StoreFolder(folder, placeID) + name
}

func DrastischeDalersKey(placeID, name string) string {
	return StoreKey(DrastischeDalersFolder, placeID, name)
}

func SterksteStijgersKey(placeID, name string) string {
	return StoreKey(SterksteStijgersFolder, placeID, name)
}

func PrettigePrijzenKey(placeID, name string) string {
	return StoreKey(PrettigePrijzenFolder, placeID, name)
}

func PriceChangesKey(placeID, name string) string {
	return StoreKey(PriceChangesFolder, placeID, name)
}
