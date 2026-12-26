package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLoadValidConfig(t *testing.T) {
	content := `
version: 1
project:
  name: test-api
  environment: staging
checks:
  http:
    - name: health
      url: https://example.com/health
      method: GET
      expected_status: 200
      timeout: 5s
`

	path := filepath.Join(t.TempDir(), "idv.yaml")

	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Project.Name != "test-api" {
		t.Errorf("unexpected project name: %s", cfg.Project.Name)
	}

	if len(cfg.Checks.HTTP) != 1 {
		t.Fatal("expected one HTTP check")
	}

	if cfg.Checks.HTTP[0].Timeout != 5*time.Second {
		t.Error("unexpected timeout")
	}
}

func TestLoadMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.yaml")

	_, err := Load(path)

	if err == nil {
		t.Fatal("expected error for missing file")
	}
}

func TestLoadInvalidYAML(t *testing.T) {
	path := filepath.Join(t.TempDir(), "idv.yaml")

	content := `project: [invalid`

	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}

	if _, err := Load(path); err == nil {
		t.Fatal("expected YAML parsing error")
	}
}

func TestLoadUnknownField(t *testing.T) {
	path := filepath.Join(t.TempDir(), "idv.yaml")

	content := `
version: 1
unknown_field: true
`

	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}

	if _, err := Load(path); err == nil {
		t.Fatal("expected unknown field error")
	}
}
