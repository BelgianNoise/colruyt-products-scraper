package pipeline

import (
	"context"
	"fmt"
	"runtime/debug"
	"strings"

	"github.com/BelgianNoise/colruyt-products-scraper/internal/database"
	"github.com/BelgianNoise/colruyt-products-scraper/internal/jobs/comparer"
	"github.com/BelgianNoise/colruyt-products-scraper/internal/jobs/inserter"
	"github.com/BelgianNoise/colruyt-products-scraper/internal/jobs/pp"
	"github.com/BelgianNoise/colruyt-products-scraper/internal/jobs/scraper"
	"github.com/BelgianNoise/colruyt-products-scraper/internal/models"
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

type jobFunc func(placeID string) (models.RunStats, error)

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
	succeeded := map[models.Job]bool{}
	var problems []string
	for _, step := range steps {
		if missing := failedDependency(step, succeeded); missing != "" {
			fmt.Printf("==========      Skipping %s (%s did not succeed)      ==========\n", step.Job, missing)
			problems = append(problems, fmt.Sprintf("%s: skipped (%s did not succeed)", step.Job, missing))
			continue
		}
		if err := RunJob(ctx, db, execID, placeID, step.Job); err != nil {
			problems = append(problems, fmt.Sprintf("%s: %v", step.Job, err))
			continue
		}
		succeeded[step.Job] = true
	}

	if len(problems) > 0 {
		return fmt.Errorf("%s", strings.Join(problems, "; "))
	}
	return nil
}

func failedDependency(step Step, succeeded map[models.Job]bool) models.Job {
	for _, dep := range step.After {
		if !succeeded[dep] {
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
	stats, err := safeRun(fn, placeID)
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

func safeRun(fn jobFunc, placeID string) (stats models.RunStats, err error) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("panic: %v\n%s", r, debug.Stack())
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	return fn(placeID)
}

func runScraper(placeID string) (models.RunStats, error) {
	result, err := scraper.New(placeID, scraper.ConfigFromEnv()).Scrape()

	s := result.Stats
	stats := models.RunStats{
		Products:       int64Ptr(int64(result.Products)),
		Promotions:     int64Ptr(int64(result.Promotions)),
		Requests:       &s.Requests,
		FailedRequests: &s.FailedRequests,
		CookieReloads:  &s.CookieReloads,
		BandwidthBytes: &s.BandwidthBytes,
	}
	if result.StorageKey != "" {
		stats.OutputKey = &result.StorageKey
	}
	return stats, err
}

func runComparer(placeID string) (models.RunStats, error) {
	fmt.Printf("==========      Comparing      ============\n")
	file, err := comparer.CompareTodayToPrevious(placeID)
	if err != nil {
		return models.RunStats{}, err
	}
	fmt.Printf("======      Compareing done! File location: %q     ======\n", file)
	return models.RunStats{OutputKey: &file}, nil
}

func runInserter(placeID string) (models.RunStats, error) {
	return models.RunStats{}, inserter.InsertLatestData(placeID)
}

func runPP(placeID string) (models.RunStats, error) {
	pp.Run(placeID)
	return models.RunStats{}, nil
}

func int64Ptr(v int64) *int64 { return &v }
