package orchestrator

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/BelgianNoise/colruyt-products-scraper/internal/database"
	"github.com/BelgianNoise/colruyt-products-scraper/internal/models"
	"github.com/robfig/cron/v3"
)

type Scheduler struct {
	db *database.OrchestratorDB
}

func NewScheduler(db *database.OrchestratorDB) *Scheduler {
	return &Scheduler{db: db}
}

// Run checks the schedules at the start of every minute until ctx is done.
func (s *Scheduler) Run(ctx context.Context) {
	fmt.Println("[scheduler] started")
	for {
		now := time.Now()
		next := now.Truncate(time.Minute).Add(time.Minute)
		select {
		case <-ctx.Done():
			fmt.Println("[scheduler] stopped")
			return
		case <-time.After(next.Sub(now)):
			s.tick(ctx, next)
		}
	}
}

// tick queues an execution for every active schedule that is due at minute t.
func (s *Scheduler) tick(ctx context.Context, t time.Time) {
	schedules, err := s.db.ListActiveSchedules(ctx)
	if err != nil {
		fmt.Printf("[scheduler] %v\n", err)
		return
	}
	for _, sc := range schedules {
		due, err := IsDue(sc, t)
		if err != nil {
			fmt.Printf("[scheduler] schedule %d: %v\n", sc.ID, err)
			continue
		}
		if !due {
			continue
		}
		id, err := s.db.EnqueueSchedule(ctx, sc, t)
		if errors.Is(err, database.ErrAlreadyTriggered) {
			continue
		}
		if err != nil {
			fmt.Printf("[scheduler] %v\n", err)
			continue
		}
		fmt.Printf("[scheduler] schedule %d (%s, %s) queued as execution %d\n", sc.ID, sc.PlaceID, sc.Mode, id)
	}
}

// IsDue reports whether schedule sc fires at minute t, evaluating its cron
// expression in its timezone.
func IsDue(sc models.Schedule, t time.Time) (bool, error) {
	spec, err := cron.ParseStandard("CRON_TZ=" + sc.Timezone + " " + sc.Cron)
	if err != nil {
		return false, fmt.Errorf("invalid cron %q in timezone %q: %w", sc.Cron, sc.Timezone, err)
	}
	t = t.Truncate(time.Minute)
	return spec.Next(t.Add(-time.Second)).Equal(t), nil
}
