package orchestrator

import (
	"context"
	"fmt"
	"time"

	"github.com/BelgianNoise/colruyt-products-scraper/internal/database"
	"github.com/BelgianNoise/colruyt-products-scraper/internal/models"
	"github.com/robfig/cron/v3"
)

type Scheduler struct {
	db       *database.OrchestratorDB
	executor *Executor
}

func NewScheduler(db *database.OrchestratorDB, executor *Executor) *Scheduler {
	return &Scheduler{db: db, executor: executor}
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

// tick triggers every active schedule that is due at minute t.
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
		if s.executor.Busy(sc.ID) {
			fmt.Printf("[scheduler] schedule %d (%s, %s) skipped: previous execution still queued or running\n", sc.ID, sc.PlaceID, sc.Mode)
			continue
		}
		claimed, err := s.db.ClaimSchedule(ctx, sc.ID, t)
		if err != nil {
			fmt.Printf("[scheduler] %v\n", err)
			continue
		}
		if !claimed {
			continue // already triggered for this minute
		}
		id := sc.ID
		job := Job{ScheduleID: &id, PlaceID: sc.PlaceID, Mode: sc.Mode, Trigger: models.TriggerCron}
		s.executor.Enqueue(job)
		fmt.Printf("[scheduler] schedule %d (%s, %s) triggered\n", sc.ID, sc.PlaceID, sc.Mode)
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
