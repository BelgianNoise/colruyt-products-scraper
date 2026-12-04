package database

import (
	"context"
	"fmt"
	"time"

	"github.com/BelgianNoise/colruyt-products-scraper/internal/models"
	"github.com/jackc/pgx/v5"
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

func (o *OrchestratorDB) ClaimSchedule(ctx context.Context, scheduleID int64, dueAt time.Time) (bool, error) {
	tag, err := o.pool.Exec(ctx, `
		UPDATE scraper.schedule
		SET last_triggered_at = $2
		WHERE id = $1 AND (last_triggered_at IS NULL OR last_triggered_at < $2)`,
		scheduleID, dueAt)
	if err != nil {
		return false, fmt.Errorf("claim schedule %d: %w", scheduleID, err)
	}
	return tag.RowsAffected() == 1, nil
}
