package checks

import (
	"context"
	"fmt"
	"sync"

	"github.com/somarkn99/intelligent-deployment-verification/internal/config"
)

type Checker interface {
	Check(context.Context, config.HTTPCheck) Result
}

type Runner struct {
	checker Checker
	workers int
}

func NewRunner(checker Checker, workers int) (*Runner, error) {
	if checker == nil {
		return nil, fmt.Errorf("checker is required")
	}

	if workers <= 0 {
		return nil, fmt.Errorf("workers must be greater than zero")
	}

	return &Runner{
		checker: checker,
		workers: workers,
	}, nil
}

func (r *Runner) Run(
	ctx context.Context,
	checks []config.HTTPCheck,
) ([]Result, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	results := make([]Result, len(checks))

	if len(checks) == 0 {
		return results, nil
	}

	workerCount := min(r.workers, len(checks))

	jobs := make(chan int)

	var wg sync.WaitGroup

	for i := 0; i < workerCount; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for index := range jobs {
				if ctx.Err() != nil {
					return
				}

				results[index] = r.checker.Check(
					ctx,
					checks[index],
				)
			}
		}()
	}

dispatch:
	for index := range checks {
		select {
		case <-ctx.Done():
			break dispatch
		case jobs <- index:
		}
	}

	close(jobs)

	wg.Wait()

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	return results, nil
}
