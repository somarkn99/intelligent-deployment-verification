package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidateCommandSuccess(t *testing.T) {
	cmd := NewRootCommand("dev")

	var output bytes.Buffer

	cmd.SetOut(&output)
	cmd.SetArgs([]string{
		"validate",
		"--config",
		"../../examples/idv.yaml",
	})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := []string{
		"Configuration is valid",
		"Project: example-api",
		"Environment: production",
		"HTTP checks: 2",
	}

	for _, value := range expected {
		if !strings.Contains(output.String(), value) {
			t.Errorf("expected output to contain %q", value)
		}
	}
}

func TestValidateCommandMissingFile(t *testing.T) {
	cmd := NewRootCommand("dev")

	path := filepath.Join(t.TempDir(), "missing.yaml")

	cmd.SetArgs([]string{"validate", "-c", path})

	err := cmd.Execute()

	if err == nil {
		t.Fatal("expected missing file error")
	}

	if !strings.Contains(err.Error(), "open configuration") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestValidateCommandInvalidConfig(t *testing.T) {
	content := `
version: 1

project:
  name: ""
  environment: production

checks:
  http:
    - name: health
      url: invalid-url
      method: GET
      expected_status: 900
      timeout: -5s
`

	path := filepath.Join(t.TempDir(), "invalid.yaml")

	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}

	cmd := NewRootCommand("dev")
	cmd.SetArgs([]string{"validate", "-c", path})

	err := cmd.Execute()

	if err == nil {
		t.Fatal("expected validation error")
	}

	expected := []string{
		"project.name",
		".url",
		"expected_status",
		"timeout",
	}

	for _, value := range expected {
		if !strings.Contains(err.Error(), value) {
			t.Errorf("expected error to contain %q", value)
		}
	}
}

func TestValidateCommandUnexpectedArguments(t *testing.T) {
	cmd := NewRootCommand("dev")

	cmd.SetArgs([]string{"validate", "unexpected"})

	if err := cmd.Execute(); err == nil {
		t.Fatal("expected unexpected argument error")
	}
}
