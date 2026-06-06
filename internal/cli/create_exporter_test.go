package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCreateExporterCommand(t *testing.T) {
	appDir := t.TempDir()
	var out bytes.Buffer
	cmd := NewRootCommand()
	if err := executeForTest(cmd, &out, "create", "exporter", "Products", "--format", "csv,excel,pdf", "--app-dir", appDir); err != nil {
		t.Fatalf("create exporter returned error: %v", err)
	}
	payload, err := os.ReadFile(filepath.Join(appDir, "internal", "exporters", "products", "exporter.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(payload), `"pdf"`) {
		t.Fatalf("expected pdf format:\n%s", string(payload))
	}
}
