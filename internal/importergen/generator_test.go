package importergen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerateImporter(t *testing.T) {
	dir := t.TempDir()
	if err := Generate(Options{AppDir: dir, Name: "Products", Sources: []string{"csv", "excel"}}); err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}
	payload, err := os.ReadFile(filepath.Join(dir, "internal", "importers", "products", "importer.go"))
	if err != nil {
		t.Fatal(err)
	}
	content := string(payload)
	for _, expected := range []string{`var Resource = "products"`, `"csv"`, `"excel"`} {
		if !strings.Contains(content, expected) {
			t.Fatalf("expected %q in generated importer:\n%s", expected, content)
		}
	}
}
