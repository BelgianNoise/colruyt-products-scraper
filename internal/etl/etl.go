package etl

import (
	"context"
	"errors"
	"fmt"
	"time"
)

type ETL[Raw, Clean any] interface {
	Name() string
	Extract(ctx context.Context) (Raw, error)
	Transform(raw Raw) (Clean, error)
	Load(ctx context.Context, data Clean) error
}

type Step string

const (
	StepExtract   Step = "extract"
	StepTransform Step = "transform"
	StepLoad      Step = "load"
)

type StepError struct {
	ETL  string
	Step Step
	Err  error
}

func (e *StepError) Error() string { return fmt.Sprintf("%s %s: %v", e.Step, e.ETL, e.Err) }
func (e *StepError) Unwrap() error { return e.Err }

func ExtractFailed(err error) bool {
	var stepErr *StepError
	return errors.As(err, &stepErr) && stepErr.Step == StepExtract
}

func Run[Raw, Clean any](ctx context.Context, job ETL[Raw, Clean]) (raw Raw, clean Clean, err error) {
	raw, err = runStep(job.Name(), StepExtract, func() (Raw, error) {
		return job.Extract(ctx)
	})
	if err != nil {
		return raw, clean, err
	}
	clean, err = runStep(job.Name(), StepTransform, func() (Clean, error) {
		return job.Transform(raw)
	})
	if err != nil {
		return raw, clean, err
	}
	_, err = runStep(job.Name(), StepLoad, func() (struct{}, error) {
		return struct{}{}, job.Load(ctx, clean)
	})
	return raw, clean, err
}

func runStep[T any](etl string, step Step, fn func() (T, error)) (T, error) {
	fmt.Printf("==========      %s %s ...      ==========\n", step, etl)
	start := time.Now()
	result, err := fn()
	took := time.Since(start).Round(time.Millisecond)
	if err != nil {
		fmt.Printf("==========      %s %s failed after %s: %v      ==========\n", step, etl, took, err)
		return result, &StepError{ETL: etl, Step: step, Err: err}
	}
	fmt.Printf("==========      %s %s done in %s      ==========\n", step, etl, took)
	return result, nil
}
