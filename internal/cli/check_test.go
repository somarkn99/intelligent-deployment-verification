package cli

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func createCheckConfig(t *testing.T, url string) string {
	t.Helper()

	content := fmt.Sprintf(`
version: 1

project:
  name: integration-test
  environment: testing

checks:
  http:
    - name: test-api
      url: %q
      method: GET
      expected_status: 200
      timeout: 2s

verification:
  samples: 1
  interval: 1s
  warmup: 0s

thresholds:
  response_time_increase_percent: 30
  error_rate_increase_pp: 2
`, url)

	path := filepath.Join(t.TempDir(), "idv.yaml")

	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}

	return path
}

func executeCheckCommand(args ...string) (string, error) {
	cmd := NewRootCommand("test")

	var output bytes.Buffer

	cmd.SetOut(&output)
	cmd.SetErr(&output)
	cmd.SetArgs(args)

	err := cmd.Execute()

	return output.String(), err
}

func TestCheckCommandSuccess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		},
	))
	defer server.Close()

	path := createCheckConfig(t, server.URL)

	output, err := executeCheckCommand(
		"check", "-c", path, "--workers", "2",
	)

	if err != nil {
		t.Fatal(err)
	}

	if ExitCode(err) != 0 {
		t.Fatal("expected exit code 0")
	}

	if !strings.Contains(output, "Result: PASSED") {
		t.Errorf("unexpected output: %s", output)
	}
}

func TestCheckCommandFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusServiceUnavailable)
		},
	))
	defer server.Close()

	path := createCheckConfig(t, server.URL)

	output, err := executeCheckCommand("check", "-c", path)

	if ExitCode(err) != 1 {
		t.Fatalf("expected exit code 1, got %v", err)
	}

	if !strings.Contains(output, "503") {
		t.Errorf("missing failure details: %s", output)
	}
}

func TestCheckCommandConnectionError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		},
	))

	url := server.URL
	server.Close()

	path := createCheckConfig(t, url)

	output, err := executeCheckCommand("check", "-c", path)

	if ExitCode(err) != 2 {
		t.Fatalf("expected exit code 2, got %v", err)
	}

	if !strings.Contains(output, "ERROR") {
		t.Errorf("missing execution error: %s", output)
	}
}

func TestCheckCommandInvalidWorkers(t *testing.T) {
	path := createCheckConfig(t, "http://localhost")

	_, err := executeCheckCommand(
		"check", "-c", path, "--workers", "0",
	)

	if err == nil || !strings.Contains(err.Error(), "workers") {
		t.Fatalf("expected workers error, got %v", err)
	}
}

func TestCheckCommandMissingConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.yaml")

	_, err := executeCheckCommand("check", "-c", path)

	if ExitCode(err) != 2 {
		t.Fatalf("expected configuration error, got %v", err)
	}
}

func TestCheckCommandInvalidConfig(t *testing.T) {
	path := createCheckConfig(t, "invalid-url")

	_, err := executeCheckCommand("check", "-c", path)

	if err == nil || !strings.Contains(err.Error(), "validation failed") {
		t.Fatalf("expected validation error, got %v", err)
	}
}

func TestCheckCommandUnexpectedArguments(t *testing.T) {
	_, err := executeCheckCommand("check", "unexpected")

	if err == nil {
		t.Fatal("expected unexpected argument error")
	}
}
