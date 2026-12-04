package database

import (
	"context"
	"errors"
	"fmt"

	"github.com/BelgianNoise/colruyt-products-scraper/internal/models"
	"github.com/jackc/pgx/v5"
)

var ErrNotFound = errors.New("not found")

func (o *OrchestratorDB) CreateExecution(ctx context.Context, scheduleID *int64, placeID string, mode models.Mode, trigger models.Trigger) (models.Execution, error) {
	rows, _ := o.pool.Query(ctx, `
		INSERT INTO scraper.execution (schedule_id, place_id, mode, trigger)
		VALUES ($1, $2, $3, $4)
		RETURNING `+columnList[models.Execution](),
		scheduleID, placeID, mode, trigger)
	e, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[models.Execution])
	if err != nil {
		return e, fmt.Errorf("create execution: %w", err)
	}
	return e, nil
}

func (o *OrchestratorDB) GetExecution(ctx context.Context, id int64) (models.Execution, error) {
	rows, _ := o.pool.Query(ctx, `
		SELECT `+columnList[models.Execution]()+`
		FROM scraper.execution WHERE id = $1`, id)
	e, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[models.Execution])
	if errors.Is(err, pgx.ErrNoRows) {
		return e, fmt.Errorf("execution %d: %w", id, ErrNotFound)
	}
	if err != nil {
		return e, fmt.Errorf("get execution %d: %w", id, err)
	}
	return e, nil
}

func (o *OrchestratorDB) FinishExecution(ctx context.Context, id int64, status models.Status, errMsg string) error {
	_, err := o.pool.Exec(ctx, `
		UPDATE scraper.execution
		SET finished_at = now(), status = $2, error = NULLIF($3, '')
		WHERE id = $1`, id, status, errMsg)
	if err != nil {
		return fmt.Errorf("finish execution %d: %w", id, err)
	}
	return nil
}
