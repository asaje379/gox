package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCreateAppCommandGeneratesProject(t *testing.T) {
	var out bytes.Buffer
	outputDir := t.TempDir()
	cmd := NewRootCommand()

	err := executeForTest(
		cmd,
		&out,
		"create", "app", "billing",
		"--module", "example.com/billing",
		"--output", outputDir,
	)
	if err != nil {
		t.Fatalf("create app returned error: %v", err)
	}

	if !strings.Contains(out.String(), "Created GoAdminX app") {
		t.Fatalf("expected success output, got %q", out.String())
	}

	if _, err := os.Stat(filepath.Join(outputDir, "billing", "cmd", "server", "main.go")); err != nil {
		t.Fatalf("expected generated server main: %v", err)
	}
}
