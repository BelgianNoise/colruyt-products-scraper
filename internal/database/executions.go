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

// ClaimExecution takes the oldest queued execution and marks it running.
// It returns ErrNotFound if the queue is empty.
func (o *OrchestratorDB) ClaimExecution(ctx context.Context) (models.Execution, error) {
	rows, _ := o.pool.Query(ctx, `
		UPDATE scraper.execution
		SET status = 'running', started_at = now()
		WHERE id = (
			SELECT id FROM scraper.execution
			WHERE status = 'queued'
			ORDER BY queued_at, id
			LIMIT 1
			FOR UPDATE SKIP LOCKED
		)
		RETURNING `+columnList[models.Execution]())
	e, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[models.Execution])
	if errors.Is(err, pgx.ErrNoRows) {
		return e, ErrNotFound
	}
	if err != nil {
		return e, fmt.Errorf("claim execution: %w", err)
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

func (o *OrchestratorDB) FailIfRunning(ctx context.Context, executionID int64, reason string) error {
	err := pgx.BeginFunc(ctx, o.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `
			UPDATE scraper.run
			SET finished_at = now(), status = 'failed', error = $2
			WHERE execution_id = $1 AND status = 'running'`, executionID, reason); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			UPDATE scraper.execution
			SET finished_at = now(), status = 'failed', error = $2
			WHERE id = $1 AND status = 'running'`, executionID, reason)
		return err
	})
	if err != nil {
		return fmt.Errorf("fail execution %d: %w", executionID, err)
	}
	return nil
}

func (o *OrchestratorDB) FailAllRunning(ctx context.Context, reason string) (int64, error) {
	var n int64
	err := pgx.BeginFunc(ctx, o.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `
			UPDATE scraper.run
			SET finished_at = now(), status = 'failed', error = $1
			WHERE status = 'running'`, reason); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `
			UPDATE scraper.execution
			SET finished_at = now(), status = 'failed', error = $1
			WHERE status = 'running'`, reason)
		n = tag.RowsAffected()
		return err
	})
	if err != nil {
		return 0, fmt.Errorf("fail running executions: %w", err)
	}
	return n, nil
}
