package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCreateImporterCommand(t *testing.T) {
	appDir := t.TempDir()
	var out bytes.Buffer
	cmd := NewRootCommand()
	if err := executeForTest(cmd, &out, "create", "importer", "Products", "--source", "csv,excel", "--app-dir", appDir); err != nil {
		t.Fatalf("create importer returned error: %v", err)
	}
	payload, err := os.ReadFile(filepath.Join(appDir, "internal", "importers", "products", "importer.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(payload), `"excel"`) {
		t.Fatalf("expected excel source:\n%s", string(payload))
	}
}
