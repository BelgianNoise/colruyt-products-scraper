package orchestrator

import (
	"context"
	"fmt"

	"github.com/BelgianNoise/colruyt-products-scraper/internal/database"
	"github.com/BelgianNoise/colruyt-products-scraper/internal/jobs/images"
	"github.com/robfig/cron/v3"
)

const imageJobTimezone = "Europe/Brussels"

func startImageJob(ctx context.Context, db *database.OrchestratorDB, spec string) (stop func(), err error) {
	ctx, cancel := context.WithCancel(ctx)
	runner := cron.New(cron.WithChain(
		cron.SkipIfStillRunning(cron.DefaultLogger),
		cron.Recover(cron.DefaultLogger),
	))
	_, err = runner.AddFunc("CRON_TZ="+imageJobTimezone+" "+spec, func() {
		fmt.Println("[images] started")
		if err := images.Run(ctx, db); err != nil {
			fmt.Printf("[images] %v\n", err)
			return
		}
		fmt.Println("[images] finished")
	})
	if err != nil {
		cancel()
		return nil, fmt.Errorf("invalid cron %q for the image job: %w", spec, err)
	}
	runner.Start()
	fmt.Printf("[images] scheduled on %q (%s)\n", spec, imageJobTimezone)
	return func() {
		cancel()
		<-runner.Stop().Done()
	}, nil
}
