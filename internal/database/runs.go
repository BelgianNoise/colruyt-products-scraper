package database

import (
	"context"
	"fmt"

	"github.com/BelgianNoise/colruyt-products-scraper/internal/models"
	"github.com/jackc/pgx/v5"
)

func (o *OrchestratorDB) StartRun(ctx context.Context, executionID *int64, placeID string, job models.Job) (int64, error) {
	var id int64
	err := o.pool.QueryRow(ctx, `
		INSERT INTO scraper.run (execution_id, place_id, job)
		VALUES ($1, $2, $3)
		RETURNING id`, executionID, placeID, job).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("start %s run: %w", job, err)
	}
	return id, nil
}

func (o *OrchestratorDB) FinishRun(ctx context.Context, id int64, status models.Status, errMsg string, stats models.RunStats) error {
	set, statArgs := setClause(stats, 4)
	args := append([]any{id, status, errMsg}, statArgs...)
	_, err := o.pool.Exec(ctx, `
		UPDATE scraper.run
		SET finished_at = now(), status = $2, error = NULLIF($3, ''), `+set+`
		WHERE id = $1`, args...)
	if err != nil {
		return fmt.Errorf("finish run %d: %w", id, err)
	}
	return nil
}

func (o *OrchestratorDB) ListRuns(ctx context.Context, executionID int64) ([]models.Run, error) {
	rows, _ := o.pool.Query(ctx, `
		SELECT `+columnList[models.Run]()+`
		FROM scraper.run WHERE execution_id = $1
		ORDER BY started_at, id`, executionID)
	runs, err := pgx.CollectRows(rows, pgx.RowToStructByName[models.Run])
	if err != nil {
		return nil, fmt.Errorf("list runs of execution %d: %w", executionID, err)
	}
	return runs, nil
}
