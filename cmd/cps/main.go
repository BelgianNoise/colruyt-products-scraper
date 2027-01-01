// Command cps scrapes Colruyt stores:
//
//	cps scrape  -place-id 605   scrape one store to storage and the database
//	cps execute -execution-id 42
//	cps process-images           save new product photos and their cutouts
//	cps serve                    run the orchestrator (scheduler + HTTP server)
//
// With ORCHESTRATOR_DB_CONNECTION_STRING set, every scrape is recorded as an
// execution and loaded into the database.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"github.com/BelgianNoise/colruyt-products-scraper/internal/env"
	"io/fs"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata" // embedded timezones: schedules work without tzdata in the image

	"github.com/BelgianNoise/colruyt-products-scraper/internal/database"
	"github.com/BelgianNoise/colruyt-products-scraper/internal/jobs/images"
	"github.com/BelgianNoise/colruyt-products-scraper/internal/models"
	"github.com/BelgianNoise/colruyt-products-scraper/internal/orchestrator"
	"github.com/BelgianNoise/colruyt-products-scraper/internal/pipeline"
	shared "github.com/BelgianNoise/colruyt-products-scraper/internal/shared"
	filestore "github.com/BelgianNoise/colruyt-products-scraper/internal/shared/file-store"

	"github.com/joho/godotenv"
)

var usage = `Usage: cps <command> [flags]

Commands:
  scrape  -place-id <id>   scrape one store to storage and the database
  execute -execution-id <id>
          run a recorded execution (created by the orchestrator)
  process-images
          save the product photos that are not in the bucket yet, with a cutout
  serve   run the orchestrator: triggers the schedules and serves HTTP
          env: LISTEN_ADDR (:8080), MAX_PARALLEL_EXECUTIONS (2),
          EXECUTION_TIMEOUT (1h), IMAGE_PROCESSING_JOB_ENABLED (true),
          IMAGE_PROCESSING_JOB_CRON (0 0 * * *); needs ` + env.OrchestratorDB + `
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	command, args := os.Args[1], os.Args[2:]

	switch command {
	case "scrape":
		scrape(args)
	case "execute":
		execute(args)
	case "process-images":
		processImages()
	case "serve":
		serve()
	case "-h", "-help", "--help", "help":
		fmt.Print(usage)
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n%s", command, usage)
		os.Exit(2)
	}
}

func scrape(args []string) {
	loadEnv()
	placeID := shared.ParsePlaceIDArgs("cps scrape", args)
	initFileStore()

	ctx := context.Background()
	db, err := database.OpenOrchestratorDB(ctx)
	if errors.Is(err, database.ErrNotConfigured) {
		fmt.Println("Only scraping to storage (" + env.OrchestratorDB + " not set)")
		if _, err := pipeline.Run(ctx, nil, placeID); err != nil {
			fail(err)
		}
		return
	}
	if err != nil {
		fail(err)
	}
	defer db.Close()

	execution, err := db.CreateManualExecution(ctx, placeID)
	if err != nil {
		fail(err)
	}
	run(ctx, db, execution)
}

func execute(args []string) {
	flags := flag.NewFlagSet("cps execute", flag.ExitOnError)
	executionID := flags.Int64("execution-id", 0, "run this recorded execution (required)")
	_ = flags.Parse(args)
	if *executionID == 0 {
		fmt.Fprint(os.Stderr, "missing -execution-id\n\n")
		flags.Usage()
		os.Exit(2)
	}

	loadEnv()
	initFileStore()
	ctx := context.Background()
	db, err := database.OpenOrchestratorDB(ctx)
	if err != nil {
		fail(err)
	}
	defer db.Close()

	execution, err := db.GetExecution(ctx, *executionID)
	if err != nil {
		fail(err)
	}
	if execution.Status != models.StatusRunning {
		fail(fmt.Errorf("execution %d has status %q, expected %q", execution.ID, execution.Status, models.StatusRunning))
	}
	run(ctx, db, execution)
}

func run(ctx context.Context, db *database.OrchestratorDB, execution models.Execution) {
	fmt.Printf("==========      Execution %d: place %s      ==========\n", execution.ID, execution.PlaceID)
	stats, err := pipeline.Run(ctx, db, execution.PlaceID)
	status, errMsg := models.StatusSuccess, ""
	if err != nil {
		status, errMsg = models.StatusFailed, err.Error()
	}
	if ferr := db.FinishExecution(ctx, execution.ID, status, errMsg, stats); ferr != nil {
		fmt.Printf("WARNING: could not record execution result: %v\n", ferr)
	}
	if err != nil {
		fail(err)
	}
	fmt.Println("==========      Execution done      ==========")
}

func processImages() {
	loadEnv()
	initFileStore()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	db, err := database.OpenOrchestratorDB(ctx)
	if err != nil {
		fail(err)
	}
	defer db.Close()
	if err := images.Run(ctx, db); err != nil {
		fail(err)
	}
}

func serve() {
	loadEnv()
	maxParallel, err := env.Int(env.MaxParallelExecutions, 2)
	if err != nil {
		fail(err)
	}
	timeout, err := env.Duration(env.ExecutionTimeout, time.Hour)
	if err != nil {
		fail(err)
	}
	cfg := orchestrator.Config{
		ListenAddr:       env.String(env.ListenAddr, ":8080"),
		MaxParallel:      maxParallel,
		ExecutionTimeout: timeout,
		ImageJobEnabled:  env.String(env.ImageProcessingJobEnabled, "true") == "true",
		ImageJobCron:     env.String(env.ImageProcessingJobCron, "0 0 * * *"),
	}
	if cfg.ImageJobEnabled {
		initFileStore()
	}
	binary, err := os.Executable()
	if err != nil {
		fail(fmt.Errorf("find own binary: %w", err))
	}
	cfg.Binary = binary

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	db, err := database.OpenOrchestratorDB(ctx)
	if err != nil {
		fail(err) // the orchestrator can't work without its database
	}
	defer db.Close()

	if err := orchestrator.Serve(ctx, db, cfg); err != nil {
		fail(err)
	}
}

func loadEnv() {
	if err := godotenv.Load(".env"); err != nil && !errors.Is(err, fs.ErrNotExist) {
		fail(err)
	}
}

func initFileStore() {
	if err := filestore.InitFileStore(); err != nil {
		fail(err)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "ERROR:", err)
	os.Exit(1)
}
