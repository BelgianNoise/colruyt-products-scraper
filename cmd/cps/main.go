// Command cps runs the Colruyt jobs for one store:
//
//	cps scrape  -place-id 605   scrape products and promotions to storage and the database
//	cps compare -place-id 605   compare today's dump with the previous day
//	cps insert  -place-id 605   insert the latest dump into the database
//	cps pp      -place-id 605   compute the prettige prijzen
//	cps execute -execution-id 42
//	cps execute -place-id 605 -mode scrape_and_advanced_compare
//	cps serve                    run the orchestrator (scheduler + HTTP server)
//
// With ORCHESTRATOR_DB_CONNECTION_STRING set, every job run (and execution) is
// recorded in the orchestrator database.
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
	"sort"
	"strings"
	"syscall"
	"time"
	_ "time/tzdata" // embedded timezones: schedules work without tzdata in the image

	"github.com/BelgianNoise/colruyt-products-scraper/internal/database"
	"github.com/BelgianNoise/colruyt-products-scraper/internal/models"
	"github.com/BelgianNoise/colruyt-products-scraper/internal/orchestrator"
	"github.com/BelgianNoise/colruyt-products-scraper/internal/pipeline"
	shared "github.com/BelgianNoise/colruyt-products-scraper/internal/shared"
	filestore "github.com/BelgianNoise/colruyt-products-scraper/internal/shared/file-store"

	"github.com/joho/godotenv"
)

var usage = `Usage: cps <command> [flags]

Commands:
  scrape  -place-id <id>   scrape products and promotions to storage and the database
  compare -place-id <id>   compare today's dump with the previous day
  insert  -place-id <id>   insert the latest dump into the database
  pp      -place-id <id>   compute the prettige prijzen
  execute -execution-id <id>
          run a recorded execution (created by the orchestrator)
  execute -place-id <id> -mode <mode>
          run all jobs of a mode, recorded as a manual execution
          modes: ` + strings.Join(modeNames(), ", ") + `
  serve   run the orchestrator: triggers the schedules and serves HTTP
          env: LISTEN_ADDR (:8080), MAX_PARALLEL_EXECUTIONS (2),
          EXECUTION_TIMEOUT (1h); needs ` + env.OrchestratorDB + `
`

// Subcommands that run a single job.
var jobCommands = map[string]models.Job{
	"scrape":  models.JobScraper,
	"compare": models.JobComparer,
	"insert":  models.JobInserter,
	"pp":      models.JobPP,
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	command, args := os.Args[1], os.Args[2:]

	switch {
	case jobCommands[command] != "":
		runJob(command, args)
	case command == "execute":
		execute(args)
	case command == "serve":
		serve()
	case command == "-h", command == "-help", command == "--help", command == "help":
		fmt.Print(usage)
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n%s - run --help for usage", command, usage)
		os.Exit(2)
	}
}

func runJob(command string, args []string) {
	loadEnv()
	placeID := shared.ParsePlaceIDArgs("cps "+command, args)
	initFileStore()

	ctx := context.Background()
	db := openOrchestratorDB(ctx)
	if db != nil {
		defer db.Close()
	}

	if err := pipeline.RunJob(ctx, db, nil, placeID, jobCommands[command]); err != nil {
		fail(err)
	}
}

func execute(args []string) {
	flags := flag.NewFlagSet("cps execute", flag.ExitOnError)
	executionID := flags.Int64("execution-id", 0, "run this recorded execution (needs "+env.OrchestratorDB+")")
	placeID := flags.String("place-id", "", "Colruyt store (place) ID, with -mode")
	mode := flags.String("mode", "", "execution mode, with -place-id: "+strings.Join(modeNames(), ", "))
	_ = flags.Parse(args)

	byID := *executionID != 0
	byMode := *placeID != "" || *mode != ""
	switch {
	case byID && byMode:
		usageError(flags, "use either -execution-id, or -place-id with -mode")
	case !byID && !byMode:
		usageError(flags, "missing -execution-id, or -place-id with -mode")
	case byMode && !shared.ValidPlaceID(*placeID):
		usageError(flags, fmt.Sprintf("invalid or missing -place-id %q", *placeID))
	case byMode && pipeline.Modes[models.Mode(*mode)] == nil:
		usageError(flags, fmt.Sprintf("invalid or missing -mode %q", *mode))
	}

	loadEnv()
	initFileStore()
	ctx := context.Background()
	db := openOrchestratorDB(ctx)
	if db != nil {
		defer db.Close()
	}

	var execution models.Execution
	switch {
	case byID:
		if db == nil {
			fail(fmt.Errorf("-execution-id needs %s", env.OrchestratorDB))
		}
		e, err := db.GetExecution(ctx, *executionID)
		if err != nil {
			fail(err)
		}
		if e.Status != models.StatusRunning {
			fail(fmt.Errorf("execution %d has status %q, expected %q", e.ID, e.Status, models.StatusRunning))
		}
		execution = e
	case db != nil:
		e, err := db.CreateExecution(ctx, nil, *placeID, models.Mode(*mode), models.TriggerManual)
		if err != nil {
			fail(err)
		}
		execution = e
	default:
		// not recorded: no orchestrator database configured
		execution = models.Execution{PlaceID: *placeID, Mode: models.Mode(*mode)}
	}

	err := pipeline.Execute(ctx, db, execution.ID, execution.PlaceID, execution.Mode)
	status, errMsg := models.StatusSuccess, ""
	if err != nil {
		status, errMsg = models.StatusFailed, err.Error()
	}
	if db != nil && execution.ID != 0 {
		if ferr := db.FinishExecution(ctx, execution.ID, status, errMsg); ferr != nil {
			fmt.Printf("WARNING: could not record execution result: %v\n", ferr)
		}
	}
	if err != nil {
		fail(err)
	}
	fmt.Println("==========      Execution done      ==========")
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

func openOrchestratorDB(ctx context.Context) *database.OrchestratorDB {
	db, err := database.OpenOrchestratorDB(ctx)
	if errors.Is(err, database.ErrNotConfigured) {
		fmt.Println("Run logging disabled (" + env.OrchestratorDB + " not set)")
		return nil
	}
	if err != nil {
		fail(err)
	}
	return db
}

func modeNames() []string {
	names := make([]string, 0, len(pipeline.Modes))
	for m := range pipeline.Modes {
		names = append(names, string(m))
	}
	sort.Strings(names)
	return names
}

func usageError(fs *flag.FlagSet, msg string) {
	fmt.Fprintf(os.Stderr, "%s\n\n", msg)
	fs.Usage()
	os.Exit(2)
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "ERROR:", err)
	os.Exit(1)
}
