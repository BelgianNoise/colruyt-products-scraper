package models

type PrettigePrijs struct {
	ProductID             int     `json:"productId"`
	LongName              string  `json:"longName"`
	SquareImage           string  `json:"squareImage"`
	BasicPrice            float64 `json:"basicPrice"`
	Benefit               string  `json:"benefit"`
	QuantityPrice         float64 `json:"quantityPrice"`
	QuantityPriceQuantity string  `json:"quantityPriceQuantity"`
	BestPrice             float64 `json:"bestPrice"`
	ThirtyDayAvg          float64 `json:"thirtyDayAvg"`
	Diff                  int     `json:"diff"` // % below the 30-day average
}
