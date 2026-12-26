package cli

import (
	"errors"
	"fmt"
	"testing"
)

func TestExitCode(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected int
	}{
		{"success", nil, 0},
		{"failed checks", ErrChecksFailed, 1},
		{"execution error", ErrCheckExecution, 2},
		{"unknown error", errors.New("unknown"), 2},
		{
			"wrapped failure",
			fmt.Errorf("verification: %w", ErrChecksFailed),
			1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := ExitCode(tt.err)

			if actual != tt.expected {
				t.Errorf(
					"expected exit code %d, got %d",
					tt.expected,
					actual,
				)
			}
		})
	}
}
