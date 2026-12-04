package comparer

import (
	"fmt"
	"github.com/BelgianNoise/colruyt-products-scraper/internal/models"
	shared "github.com/BelgianNoise/colruyt-products-scraper/internal/shared"
	filestore "github.com/BelgianNoise/colruyt-products-scraper/internal/shared/file-store"
	util "github.com/BelgianNoise/colruyt-products-scraper/internal/shared/file-store/util"
	"sort"
	"time"
)

func CompareTodayToPrevious(placeID string) (
	jsonFileLocation string,
	e error,
) {
	objects, err := util.ListProductKeysNewestFirst(placeID)
	if err != nil {
		return "", err
	}
	if len(objects) == 0 {
		return "", fmt.Errorf("no product files found in storage")
	}
	latestKey := objects[0]
	lastFileTime, err := shared.ParseProductsFileName(latestKey)
	if err != nil {
		return "", err
	}
	today := time.Now().UTC().Format(time.DateOnly)
	if lastFileTime.Format(time.DateOnly) != today {
		return "", fmt.Errorf("no file found for today, last file: %q, today: %q", latestKey, today)
	}

	// objects is ordered from most recent to oldest
	var previousFile string
	for _, file := range objects {
		fileTime, err := shared.ParseProductsFileName(file)
		if err != nil {
			continue
		}
		if fileTime.Before(lastFileTime.Add(-23 * time.Hour)) {
			previousFile = file
			break
		}
	}

	if previousFile == "" || latestKey == "" {
		return "", fmt.Errorf("no previous file %q or last file %q", previousFile, latestKey)
	}

	jsonFileLocation, changes, errCompare := Compare(placeID, latestKey, previousFile, false)
	if errCompare != nil {
		return "", fmt.Errorf("error comparing %q to %q: %v", latestKey, previousFile, errCompare)
	}

	println("Sorting changes...")

	var increases = []models.PriceDifference{}
	var decreases = []models.PriceDifference{}
	for _, d := range changes {
		if d.PriceChangePercentage >= 0.01 {
			increases = append(increases, d)
		} else if d.PriceChangePercentage <= -0.01 {
			decreases = append(decreases, d)
		}
	}
	sort.Slice(increases, func(i, j int) bool {
		return increases[i].PriceChangePercentage > increases[j].PriceChangePercentage
	})
	sort.Slice(decreases, func(i, j int) bool {
		return decreases[i].PriceChangePercentage < decreases[j].PriceChangePercentage
	})

	println("Saving decreases...")
	err = filestore.GetS3FileStore().PutJSON(util.DrastischeDalersKey(placeID, "dd.json"), map[string]interface{}{
		"date": time.Now(),
		"data": decreases,
	})
	if err != nil {
		return "", err
	}
	decMiniLength := 10
	if len(decreases) < decMiniLength {
		decMiniLength = len(decreases)
	}
	err = filestore.GetS3FileStore().PutJSON(util.DrastischeDalersKey(placeID, "dd-mini.json"), map[string]interface{}{
		"date": time.Now(),
		"data": decreases[:decMiniLength],
	})
	if err != nil {
		return "", err
	}
	println("Done saving decreases!")

	println("Saving increases...")
	err = filestore.GetS3FileStore().PutJSON(util.SterksteStijgersKey(placeID, "ss.json"), map[string]interface{}{
		"date": time.Now(),
		"data": increases,
	})
	if err != nil {
		return "", err
	}
	increasesMiniLength := 10
	if len(increases) < increasesMiniLength {
		increasesMiniLength = len(increases)
	}
	err = filestore.GetS3FileStore().PutJSON(util.SterksteStijgersKey(placeID, "ss-mini.json"), map[string]interface{}{
		"date": time.Now(),
		"data": increases[:increasesMiniLength],
	})
	if err != nil {
		return "", err
	}
	println("Done saving increases!")

	return jsonFileLocation, nil
}
