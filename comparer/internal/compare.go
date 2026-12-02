package internal

import (
	"errors"
	"fmt"
	shared "shared/pkg"
	filestore "shared/pkg/file-store"
	util "shared/pkg/file-store/util"
	"strings"
)

func Compare(
	laterFile string,
	earlierFile string,
	excludePromotions bool,
) (
	jsonFileLocation string,
	diff []shared.PriceDifference,
	err error,
) {
	fmt.Printf("Comparing %q to %q\n", laterFile, earlierFile)

	key := fmt.Sprintf(
		"price-changes/%v_%v/promotions-%v.json",
		strings.TrimSuffix(earlierFile, ".json"),
		strings.TrimSuffix(laterFile, ".json"),
		!excludePromotions,
	)

	diff, err = filestore.GetJSON[[]shared.PriceDifference](key)
	if err == nil {
		fmt.Printf("Already compared %q to %q\n", laterFile, earlierFile)
		return key, diff, nil
	}
	if !errors.Is(err, filestore.ErrNotFound) {
		return "", diff, err
	}

	laterList, err := util.GetProductsFromFileStore(laterFile)
	if err != nil {
		return "", diff, err
	}
	earlierList, err := util.GetProductsFromFileStore(earlierFile)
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
