package cli

import "errors"

var (
	ErrChecksFailed   = errors.New("one or more health checks failed")
	ErrCheckExecution = errors.New("one or more health checks could not be completed")
)

func ExitCode(err error) int {
	switch {
	case err == nil:
		return 0
	case errors.Is(err, ErrChecksFailed):
		return 1
	default:
		return 2
	}
}
