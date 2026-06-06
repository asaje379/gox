package exportergen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerateExporter(t *testing.T) {
	dir := t.TempDir()
	if err := Generate(Options{AppDir: dir, Name: "Products", Formats: []string{"csv", "excel", "pdf"}}); err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}
	payload, err := os.ReadFile(filepath.Join(dir, "internal", "exporters", "products", "exporter.go"))
	if err != nil {
		t.Fatal(err)
	}
	content := string(payload)
	for _, expected := range []string{`var Resource = "products"`, `"csv"`, `"excel"`, `"pdf"`} {
		if !strings.Contains(content, expected) {
			t.Fatalf("expected %q in generated exporter:\n%s", expected, content)
		}
	}
}
