package pipeline

import (
	"context"
	"errors"
	"fmt"
	"runtime/debug"
	"strings"

	"github.com/BelgianNoise/colruyt-products-scraper/internal/database"
	"github.com/BelgianNoise/colruyt-products-scraper/internal/etl"
	"github.com/BelgianNoise/colruyt-products-scraper/internal/jobs/comparer"
	"github.com/BelgianNoise/colruyt-products-scraper/internal/jobs/inserter"
	"github.com/BelgianNoise/colruyt-products-scraper/internal/jobs/pp"
	"github.com/BelgianNoise/colruyt-products-scraper/internal/jobs/scraper"
	"github.com/BelgianNoise/colruyt-products-scraper/internal/models"
	util "github.com/BelgianNoise/colruyt-products-scraper/internal/shared/file-store/util"
)

type Step struct {
	Job   models.Job
	After []models.Job
}

var Modes = map[models.Mode][]Step{
	models.ModeScrapeOnly: {
		{Job: models.JobScraper},
	},
	models.ModeScrapeAndInsert: {
		{Job: models.JobScraper},
		{Job: models.JobInserter, After: []models.Job{models.JobScraper}},
	},
	models.ModeScrapeAndBasicCompare: {
		{Job: models.JobScraper},
		{Job: models.JobComparer, After: []models.Job{models.JobScraper}},
	},
	models.ModeScrapeAndAdvancedCompare: {
		{Job: models.JobScraper},
		{Job: models.JobComparer, After: []models.Job{models.JobScraper}},
		{Job: models.JobInserter, After: []models.Job{models.JobScraper}},
		{Job: models.JobPP, After: []models.Job{models.JobInserter}},
	},
}

// errNotLoaded fails the scraper job, but not the jobs after it: those read the
// saved files, not the new database.
var errNotLoaded = errors.New("scraped and saved, but not loaded into the database")

type jobFunc func(ctx context.Context, db *database.OrchestratorDB, placeID string) (models.RunStats, error)

var jobs = map[models.Job]jobFunc{
	models.JobScraper:  runScraper,
	models.JobComparer: runComparer,
	models.JobInserter: runInserter,
	models.JobPP:       runPP,
}

func IsJob(job models.Job) bool {
	_, ok := jobs[job]
	return ok
}

func Execute(ctx context.Context, db *database.OrchestratorDB, executionID int64, placeID string, mode models.Mode) error {
	steps, ok := Modes[mode]
	if !ok {
		return fmt.Errorf("unknown mode %q", mode)
	}
	var execID *int64
	if executionID != 0 {
		execID = &executionID
	}

	fmt.Printf("==========      Execution %d: %s for place %s      ==========\n", executionID, mode, placeID)
	hasOutput := map[models.Job]bool{}
	var problems []string
	for _, step := range steps {
		if missing := failedDependency(step, hasOutput); missing != "" {
			fmt.Printf("==========      Skipping %s (%s did not succeed)      ==========\n", step.Job, missing)
			problems = append(problems, fmt.Sprintf("%s: skipped (%s did not succeed)", step.Job, missing))
			continue
		}
		err := RunJob(ctx, db, execID, placeID, step.Job)
		if err != nil {
			problems = append(problems, fmt.Sprintf("%s: %v", step.Job, err))
		}
		hasOutput[step.Job] = err == nil || errors.Is(err, errNotLoaded)
	}

	if len(problems) > 0 {
		return fmt.Errorf("%s", strings.Join(problems, "; "))
	}
	return nil
}

func failedDependency(step Step, hasOutput map[models.Job]bool) models.Job {
	for _, dep := range step.After {
		if !hasOutput[dep] {
			return dep
		}
	}
	return ""
}

func RunJob(ctx context.Context, db *database.OrchestratorDB, executionID *int64, placeID string, job models.Job) error {
	fn, ok := jobs[job]
	if !ok {
		return fmt.Errorf("unknown job %q", job)
	}
	rec := recorder{db}
	runID := rec.startRun(ctx, executionID, placeID, job)
	stats, err := safeRun(ctx, fn, db, placeID)
	if err != nil {
		fmt.Printf("==========      %s failed: %v      ==========\n", job, err)
		rec.finishRun(ctx, runID, models.StatusFailed, err.Error(), stats)
		return err
	}
	rec.finishRun(ctx, runID, models.StatusSuccess, "", stats)
	return nil
}

type recorder struct {
	db *database.OrchestratorDB
}

func (r recorder) startRun(ctx context.Context, executionID *int64, placeID string, job models.Job) int64 {
	if r.db == nil {
		return 0
	}
	id, err := r.db.StartRun(ctx, executionID, placeID, job)
	if err != nil {
		fmt.Printf("WARNING: could not record run: %v\n", err)
	}
	return id
}

func (r recorder) finishRun(ctx context.Context, runID int64, status models.Status, errMsg string, stats models.RunStats) {
	if r.db == nil || runID == 0 {
		return
	}
	if err := r.db.FinishRun(ctx, runID, status, errMsg, stats); err != nil {
		fmt.Printf("WARNING: could not record run result: %v\n", err)
	}
}

func safeRun(ctx context.Context, fn jobFunc, db *database.OrchestratorDB, placeID string) (stats models.RunStats, err error) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("panic: %v\n%s", r, debug.Stack())
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	return fn(ctx, db, placeID)
}

func runScraper(ctx context.Context, db *database.OrchestratorDB, placeID string) (models.RunStats, error) {
	s := scraper.New(placeID, scraper.ConfigFromEnv())

	products, _, productsErr := etl.Run(ctx, &etl.ProductsETL{DB: db, PlaceID: placeID, Scraper: s})
	if etl.ExtractFailed(productsErr) {
		return scraperStats(s, products, etl.RawPromotions{}), productsErr
	}

	promotions, _, promotionsErr := etl.Run(ctx, &etl.PromotionsETL{DB: db, Products: products, Scraper: s})
	stats := scraperStats(s, products, promotions)
	err := errors.Join(productsErr, promotionsErr)
	if err == nil && db != nil {
		err = db.RefreshBestPrices(ctx, placeID)
	}
	if err != nil && !etl.ExtractFailed(promotionsErr) {
		err = fmt.Errorf("%w: %w", errNotLoaded, err)
	}
	return stats, err
}

func scraperStats(s *scraper.Scraper, products etl.RawProducts, promotions etl.RawPromotions) models.RunStats {
	requests := s.Stats()
	stats := models.RunStats{
		Products:       int64Ptr(int64(len(products.Products))),
		Promotions:     int64Ptr(int64(len(promotions.Promotions))),
		Requests:       &requests.Requests,
		FailedRequests: &requests.FailedRequests,
		CookieReloads:  &requests.CookieReloads,
		BandwidthBytes: &requests.BandwidthBytes,
	}
	if products.DumpName != "" {
		key := util.StoreKey(util.ProductsFolder, products.PlaceID, products.DumpName)
		stats.OutputKey = &key
	}
	return stats
}

func runComparer(_ context.Context, _ *database.OrchestratorDB, placeID string) (models.RunStats, error) {
	fmt.Printf("==========      Comparing      ============\n")
	file, err := comparer.CompareTodayToPrevious(placeID)
	if err != nil {
		return models.RunStats{}, err
	}
	fmt.Printf("======      Compareing done! File location: %q     ======\n", file)
	return models.RunStats{OutputKey: &file}, nil
}

func runInserter(_ context.Context, _ *database.OrchestratorDB, placeID string) (models.RunStats, error) {
	return models.RunStats{}, inserter.InsertLatestData(placeID)
}

func runPP(_ context.Context, _ *database.OrchestratorDB, placeID string) (models.RunStats, error) {
	pp.Run(placeID)
	return models.RunStats{}, nil
}

func int64Ptr(v int64) *int64 { return &v }
