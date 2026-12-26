package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestRootCommandVersion(t *testing.T) {
	cmd := NewRootCommand("0.1.0")

	var output bytes.Buffer

	cmd.SetOut(&output)
	cmd.SetArgs([]string{"--version"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := "idv version 0.1.0"
	actual := strings.TrimSpace(output.String())

	if actual != expected {
		t.Errorf("expected %q, got %q", expected, actual)
	}
}

func TestRootCommandHelp(t *testing.T) {
	cmd := NewRootCommand("dev")

	var output bytes.Buffer

	cmd.SetOut(&output)
	cmd.SetArgs([]string{"--help"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(output.String(), "Intelligent Deployment Verification") {
		t.Error("expected application description in help output")
	}
}
