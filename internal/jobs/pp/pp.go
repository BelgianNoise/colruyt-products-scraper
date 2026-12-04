package pp

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/BelgianNoise/colruyt-products-scraper/internal/database"
	"github.com/BelgianNoise/colruyt-products-scraper/internal/models"
	filestore "github.com/BelgianNoise/colruyt-products-scraper/internal/shared/file-store"
	util "github.com/BelgianNoise/colruyt-products-scraper/internal/shared/file-store/util"
)

func Run(placeID string) {
	store := filestore.GetS3FileStore()

	results, err := doQuery()
	if err != nil {
		panic(err)
	}

	fmt.Printf("Got %d results\n", len(results))

	// Move existing pp.json to pp-old.json
	if err := store.Copy(util.PrettigePrijzenKey(placeID, "pp.json"), util.PrettigePrijzenKey(placeID, "pp-old.json")); err != nil {
		panic(err)
	}
	fmt.Println("Moved pp.json to pp-old.json")
	// Delete pp.json
	if err := store.Delete(util.PrettigePrijzenKey(placeID, "pp.json")); err != nil {
		panic(err)
	}
	fmt.Println("Deleted pp.json")

	// Save new results to pp.json
	doc := docObject{
		Date: time.Now(),
		Data: results,
	}
	if err := store.PutJSON(util.PrettigePrijzenKey(placeID, "pp.json"), doc); err != nil {
		println("Issue writing to storage: " + err.Error())
		panic(err)
	}

	// Save mini results to pp-mini.json
	ppMiniLength := 10
	if len(results) < ppMiniLength {
		ppMiniLength = len(results)
	}
	miniDoc := docObject{
		Date: time.Now(),
		Data: results[:ppMiniLength],
	}
	if err := store.PutJSON(util.PrettigePrijzenKey(placeID, "pp-mini.json"), miniDoc); err != nil {
		println("Issue writing to storage: " + err.Error())
		panic(err)
	}

	fmt.Println("Starting compare...")

	// Get pp-old.json to compare later
	oldDoc, err := filestore.GetJSON[docObject](util.PrettigePrijzenKey(placeID, "pp-old.json"))
	if err != nil {
		panic(err)
	}
	// Parse to map for easy comparison
	oldMap := make(map[int]models.PrettigePrijs)
	for _, result := range oldDoc.Data {
		oldMap[result.ProductID] = result
	}

	// Compare new results to old results
	var newResults = []models.PrettigePrijs{}
	for _, result := range results {
		oldResult, ok := oldMap[result.ProductID]
		if !ok {
			newResults = append(newResults, result)
		} else if result.Diff-oldResult.Diff > 5 {
			newResults = append(newResults, result)
		}
	}
	fmt.Printf("There are %d new great deals!\n", len(newResults))
	// Save the compared results to pp-changes.json
	changesDoc := docObject{
		Date: time.Now(),
		Data: newResults,
	}
	if err := store.PutJSON(util.PrettigePrijzenKey(placeID, "pp-changes.json"), changesDoc); err != nil {
		println("Issue writing to storage: " + err.Error())
		panic(err)
	}
	// Save mini compared results to pp-changes-mini.json
	changesMiniLength := 10
	if len(newResults) < changesMiniLength {
		changesMiniLength = len(newResults)
	}
	changesMiniDoc := docObject{
		Date: time.Now(),
		Data: newResults[:changesMiniLength],
	}
	if err := store.PutJSON(util.PrettigePrijzenKey(placeID, "pp-changes-mini.json"), changesMiniDoc); err != nil {
		println("Issue writing to storage: " + err.Error())
		panic(err)
	}

	fmt.Println("PP Done, leggo!")
}

type docObject struct {
	Date time.Time              `json:"date"`
	Data []models.PrettigePrijs `json:"data"`
}

func doQuery() (results []models.PrettigePrijs, err error) {
	db, err := database.OpenProductsDB(context.Background())
	if err != nil {
		return nil, err
	}
	defer db.Close()

	println("Executing query...")
	rows, err := db.GetPrettigePrijzen(context.Background())
	if err != nil {
		return nil, err
	}
	println("Query executed.")

	// Products can have multiple promotions at the same time:
	// keep the result with the highest diff.
	resMap := make(map[int]models.PrettigePrijs)
	for _, r := range rows {
		if existing, ok := resMap[r.ProductID]; !ok || r.Diff > existing.Diff {
			resMap[r.ProductID] = r
		}
	}
	for _, result := range resMap {
		results = append(results, result)
	}
	// Resort because we used a map
	sort.Slice(results, func(i, j int) bool {
		return results[i].Diff > results[j].Diff
	})
	return results, nil
}
