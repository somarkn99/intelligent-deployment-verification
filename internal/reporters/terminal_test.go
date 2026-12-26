package reporters

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/somarkn99/intelligent-deployment-verification/internal/checks"
)

func TestPrintResults(t *testing.T) {
	results := []checks.Result{
		{
			Name:           "healthy-api",
			Status:         checks.StatusPass,
			ExpectedStatus: 200,
			ActualStatus:   200,
			Duration:       100 * time.Millisecond,
		},
		{
			Name:           "unavailable-api",
			Status:         checks.StatusFail,
			ExpectedStatus: 200,
			ActualStatus:   503,
			Duration:       200 * time.Millisecond,
			Error:          "expected HTTP 200, got HTTP 503",
		},
		{
			Name:           "timeout-api",
			Status:         checks.StatusError,
			ExpectedStatus: 200,
			Duration:       5 * time.Second,
			Error:          "request timeout",
		},
	}

	var output bytes.Buffer

	summary, err := PrintResults(&output, results)
	if err != nil {
		t.Fatal(err)
	}

	expected := Summary{
		Total:  3,
		Passed: 1,
		Failed: 1,
		Errors: 1,
	}

	if summary != expected {
		t.Fatalf("expected %+v, got %+v", expected, summary)
	}

	values := []string{
		"healthy-api",
		"unavailable-api",
		"timeout-api",
		"PASS",
		"FAIL",
		"ERROR",
		"503",
		"100ms",
		"request timeout",
		"Total: 3",
		"Passed: 1",
		"Failed: 1",
		"Errors: 1",
	}

	for _, value := range values {
		if !strings.Contains(output.String(), value) {
			t.Errorf("missing output: %q", value)
		}
	}
}

func TestPrintResultsEmpty(t *testing.T) {
	var output bytes.Buffer

	summary, err := PrintResults(&output, nil)
	if err != nil {
		t.Fatal(err)
	}

	if summary != (Summary{}) {
		t.Errorf("expected empty summary, got %+v", summary)
	}
}

type failingWriter struct{}

func (failingWriter) Write(p []byte) (int, error) {
	return 0, errors.New("write failure")
}

func TestPrintResultsWriterFailure(t *testing.T) {
	_, err := PrintResults(failingWriter{}, []checks.Result{
		{Name: "test", Status: checks.StatusPass},
	})

	if err == nil {
		t.Fatal("expected writer error")
	}
}
