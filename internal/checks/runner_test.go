package checks

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"github.com/somarkn99/intelligent-deployment-verification/internal/config"
)

type mockChecker struct {
	active    atomic.Int32
	maxActive atomic.Int32
	executed  atomic.Int32
	delay     time.Duration
}

func (m *mockChecker) Check(
	ctx context.Context,
	check config.HTTPCheck,
) Result {
	current := m.active.Add(1)
	defer m.active.Add(-1)

	m.executed.Add(1)

	for {
		maximum := m.maxActive.Load()

		if current <= maximum {
			break
		}

		if m.maxActive.CompareAndSwap(maximum, current) {
			break
		}
	}

	select {
	case <-ctx.Done():
		return Result{
			Name:   check.Name,
			Status: StatusError,
			Error:  ctx.Err().Error(),
		}

	case <-time.After(m.delay):
		return Result{
			Name:   check.Name,
			Status: StatusPass,
		}
	}
}

func generateChecks(count int) []config.HTTPCheck {
	checks := make([]config.HTTPCheck, count)

	for i := range checks {
		checks[i] = config.HTTPCheck{
			Name: fmt.Sprintf("service-%d", i),
		}
	}

	return checks
}

func TestRunnerSuccess(t *testing.T) {
	checker := &mockChecker{}

	runner, err := NewRunner(checker, 5)
	if err != nil {
		t.Fatal(err)
	}

	results, err := runner.Run(
		context.Background(),
		generateChecks(20),
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(results) != 20 {
		t.Fatalf("expected 20 results, got %d", len(results))
	}

	if checker.executed.Load() != 20 {
		t.Fatal("not all checks were executed")
	}

	for _, result := range results {
		if result.Status != StatusPass {
			t.Errorf("unexpected status: %s", result.Status)
		}
	}
}

func TestRunnerConcurrencyLimit(t *testing.T) {
	checker := &mockChecker{
		delay: 10 * time.Millisecond,
	}

	runner, err := NewRunner(checker, 3)
	if err != nil {
		t.Fatal(err)
	}

	_, err = runner.Run(
		context.Background(),
		generateChecks(30),
	)

	if err != nil {
		t.Fatal(err)
	}

	maximum := checker.maxActive.Load()

	if maximum > 3 {
		t.Fatalf("concurrency limit exceeded: %d", maximum)
	}

	if maximum < 2 {
		t.Fatal("expected concurrent execution")
	}

	t.Logf("Maximum concurrent checks: %d", maximum)
}

func TestRunnerPreservesOrder(t *testing.T) {
	checker := &mockChecker{}

	runner, err := NewRunner(checker, 5)
	if err != nil {
		t.Fatal(err)
	}

	checks := generateChecks(100)

	results, err := runner.Run(context.Background(), checks)
	if err != nil {
		t.Fatal(err)
	}

	if len(results) != len(checks) {
		t.Fatal("unexpected result count")
	}

	for i, result := range results {
		if result.Name != checks[i].Name {
			t.Errorf(
				"index %d: expected %s, got %s",
				i,
				checks[i].Name,
				result.Name,
			)
		}
	}
}

func TestRunnerEmptyChecks(t *testing.T) {
	runner, err := NewRunner(&mockChecker{}, 5)
	if err != nil {
		t.Fatal(err)
	}

	results, err := runner.Run(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}

	if len(results) != 0 {
		t.Fatal("expected empty results")
	}
}

func TestRunnerInvalidWorkers(t *testing.T) {
	for _, workers := range []int{0, -1, -10} {
		_, err := NewRunner(&mockChecker{}, workers)

		if err == nil {
			t.Errorf("expected error for %d workers", workers)
		}
	}
}

func TestRunnerNilChecker(t *testing.T) {
	_, err := NewRunner(nil, 5)

	if err == nil {
		t.Fatal("expected nil checker error")
	}
}

func TestRunnerCancelledContext(t *testing.T) {
	checker := &mockChecker{}

	runner, err := NewRunner(checker, 5)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err = runner.Run(ctx, generateChecks(20))

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}

	if checker.executed.Load() != 0 {
		t.Fatal("no checks should have executed")
	}
}

func TestRunnerCancellationDuringExecution(t *testing.T) {
	checker := &mockChecker{
		delay: time.Second,
	}

	runner, err := NewRunner(checker, 3)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		50*time.Millisecond,
	)
	defer cancel()

	results, err := runner.Run(ctx, generateChecks(100))

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected deadline exceeded, got %v", err)
	}

	if results != nil {
		t.Fatal("expected no partial results")
	}

	if checker.active.Load() != 0 {
		t.Fatal("workers are still active")
	}

	if checker.executed.Load() >= 100 {
		t.Fatal("expected execution to stop early")
	}
}

func TestRunnerMoreWorkersThanChecks(t *testing.T) {
	checker := &mockChecker{}

	runner, err := NewRunner(checker, 100)
	if err != nil {
		t.Fatal(err)
	}

	results, err := runner.Run(
		context.Background(),
		generateChecks(2),
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(results) != 2 {
		t.Fatal("expected two results")
	}
}
