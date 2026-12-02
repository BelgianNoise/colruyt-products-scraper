package shared

func CompareLists(
	laterList []Product,
	earlierList []Product,
	excludePromotions bool,
) (
	diff []PriceDifference,
	up int,
	down int,
) {
	for _, laterProduct := range laterList {
		for _, earlierProduct := range earlierList {
			if laterProduct.ProductID == earlierProduct.ProductID {
				// Don't include promotions
				if excludePromotions && (laterProduct.Price.IsRedPrice || earlierProduct.Price.IsRedPrice) {
					continue
				}
				if laterProduct.Price.BasicPrice != 0 && earlierProduct.Price.BasicPrice != 0 {
					if laterProduct.Price.BasicPrice != earlierProduct.Price.BasicPrice {
						change := laterProduct.Price.BasicPrice - earlierProduct.Price.BasicPrice
						diff = append(diff, PriceDifference{
							LongName:              laterProduct.LongName,
							PriceChange:           change,
							PriceChangePercentage: (change) / earlierProduct.Price.BasicPrice,
							InvolvesPromotion:     len(laterProduct.Promotion) > 0 || len(earlierProduct.Promotion) > 0 || laterProduct.Price.IsRedPrice || earlierProduct.Price.IsRedPrice,
							OldPrice:              earlierProduct.Price,
							Price:                 laterProduct.Price,
							Product:               laterProduct,
						})
						if change > 0 {
							up++
						} else {
							down++
						}
					}
				}
				// product found, no need to keep looping
				break
			}
		}
	}

	return diff, up, down
}
