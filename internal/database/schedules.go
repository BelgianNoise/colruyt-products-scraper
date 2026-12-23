package database

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/BelgianNoise/colruyt-products-scraper/internal/models"
	"github.com/jackc/pgx/v5"
)

var (
	ErrAlreadyTriggered = errors.New("already triggered for this minute")
	ErrAlreadyActive    = errors.New("previous execution still queued or running")
)

func (o *OrchestratorDB) ListActiveSchedules(ctx context.Context) ([]models.Schedule, error) {
	rows, _ := o.pool.Query(ctx, `
		SELECT `+qualifiedColumnList[models.Schedule]("sc")+`
		FROM scraper.schedule sc
		JOIN scraper.store st ON st.place_id = sc.place_id
		WHERE sc.enabled AND st.enabled
		ORDER BY sc.id`)
	schedules, err := pgx.CollectRows(rows, pgx.RowToStructByName[models.Schedule])
	if err != nil {
		return nil, fmt.Errorf("list active schedules: %w", err)
	}
	return schedules, nil
}

// EnqueueSchedule marks the schedule as triggered for minute dueAt and queues an
// execution for it. Nothing is changed when it returns ErrAlreadyTriggered or
// ErrAlreadyActive.
func (o *OrchestratorDB) EnqueueSchedule(ctx context.Context, sc models.Schedule, dueAt time.Time) (int64, error) {
	var id int64
	err := pgx.BeginFunc(ctx, o.pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `
			UPDATE scraper.schedule
			SET last_triggered_at = $2
			WHERE id = $1 AND (last_triggered_at IS NULL OR last_triggered_at < $2)`,
			sc.ID, dueAt)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrAlreadyTriggered
		}
		err = tx.QueryRow(ctx, `
			INSERT INTO scraper.execution (schedule_id, place_id, mode, trigger, status, started_at)
			VALUES ($1, $2, $3, 'cron', 'queued', NULL)
			ON CONFLICT (schedule_id) WHERE status IN ('queued', 'running') DO NOTHING
			RETURNING id`, sc.ID, sc.PlaceID, sc.Mode).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrAlreadyActive
		}
		return err
	})
	if err != nil {
		return 0, fmt.Errorf("enqueue schedule %d: %w", sc.ID, err)
	}
	return id, nil
}
