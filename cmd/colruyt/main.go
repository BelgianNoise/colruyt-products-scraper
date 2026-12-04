// Command colruyt runs the Colruyt jobs. Each subcommand works on one store:
//
//	colruyt scrape  -place-id 605   scrape products and promotions to storage
//	colruyt compare -place-id 605   compare today's dump with the previous day
//	colruyt insert  -place-id 605   insert the latest dump into the database
//	colruyt pp      -place-id 605   compute the prettige prijzen
package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/BelgianNoise/colruyt-products-scraper/internal/jobs/comparer"
	"github.com/BelgianNoise/colruyt-products-scraper/internal/jobs/inserter"
	"github.com/BelgianNoise/colruyt-products-scraper/internal/jobs/pp"
	"github.com/BelgianNoise/colruyt-products-scraper/internal/jobs/scraper"
	shared "github.com/BelgianNoise/colruyt-products-scraper/internal/shared"
	filestore "github.com/BelgianNoise/colruyt-products-scraper/internal/shared/file-store"

	"github.com/joho/godotenv"
)

const usage = `Usage: colruyt <command> -place-id <id>

Commands:
  scrape    scrape products and promotions to storage
  compare   compare today's dump with the previous day
  insert    insert the latest dump into the database
  pp        compute the prettige prijzen
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	command, args := os.Args[1], os.Args[2:]

	switch command {
	case "scrape":
		placeID := setup(command, args)
		scraper.InitVariables()
		scraper.LoadCookies()
		scraper.Scrape(placeID)
	case "compare":
		placeID := setup(command, args)
		fmt.Printf("==========      Comparing      ============\n")
		file, errCompare := comparer.CompareTodayToPrevious(placeID)
		if errCompare != nil {
			panic(errCompare)
		}
		fmt.Printf("======      Compareing done! File location: %q     ======\n", file)
	case "insert":
		placeID := setup(command, args)
		if err := inserter.InsertLatestData(placeID); err != nil {
			panic(err)
		}
	case "pp":
		placeID := setup(command, args)
		pp.Run(placeID)
	case "-h", "-help", "--help", "help":
		fmt.Print(usage)
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n%s - run --help for usage", command, usage)
		os.Exit(2)
	}
}

func setup(command string, args []string) string {
	if err := godotenv.Load(".env"); err != nil && !errors.Is(err, fs.ErrNotExist) {
		panic(err)
	}
	placeID := shared.ParsePlaceIDArgs("colruyt "+command, args)
	if err := filestore.InitFileStore(); err != nil {
		panic(err)
	}
	return placeID
}
