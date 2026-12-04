package comparer

import (
	"errors"
	"fmt"
	"github.com/BelgianNoise/colruyt-products-scraper/internal/models"
	shared "github.com/BelgianNoise/colruyt-products-scraper/internal/shared"
	filestore "github.com/BelgianNoise/colruyt-products-scraper/internal/shared/file-store"
	util "github.com/BelgianNoise/colruyt-products-scraper/internal/shared/file-store/util"
	"strings"
)

func Compare(
	placeID string,
	laterFile string,
	earlierFile string,
	excludePromotions bool,
) (
	jsonFileLocation string,
	diff []models.PriceDifference,
	err error,
) {
	fmt.Printf("Comparing %q to %q\n", laterFile, earlierFile)

	key := util.PriceChangesKey(placeID, fmt.Sprintf(
		"%v_%v/promotions-%v.json",
		strings.TrimSuffix(earlierFile, ".json"),
		strings.TrimSuffix(laterFile, ".json"),
		!excludePromotions,
	))

	diff, err = filestore.GetJSON[[]models.PriceDifference](key)
	if err == nil {
		fmt.Printf("Already compared %q to %q\n", laterFile, earlierFile)
		return key, diff, nil
	}
	if !errors.Is(err, filestore.ErrNotFound) {
		return "", diff, err
	}

	laterList, err := util.GetProductsFromFileStore(placeID, laterFile)
	if err != nil {
		return "", diff, err
	}
	earlierList, err := util.GetProductsFromFileStore(placeID, earlierFile)
	if err != nil {
		return "", diff, err
	}

	diff, up, down := shared.CompareLists(laterList, earlierList, excludePromotions)

	fmt.Printf("%d products have changed prices (up: %d | down: %d)\n", len(diff), up, down)

	if err := filestore.GetS3FileStore().PutJSON(key, diff); err != nil {
		return "", diff, err
	}

	return key, diff, nil
}
