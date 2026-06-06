package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

func TestRenderDirRendersFilesAndPaths(t *testing.T) {
	source := fstest.MapFS{
		"app/{{ .AppName }}/README.md.tmpl": {
			Data: []byte("# {{ .AppName }}\nmodule={{ .ModulePath }}\n"),
		},
		"app/{{ .AppName }}/cmd/server/main.go.tmpl": {
			Data: []byte("package main\n\nfunc main() {}\n"),
		},
	}

	destination := t.TempDir()
	renderer := NewRenderer(source)

	err := renderer.RenderDir("app", destination, TemplateData{
		"AppName":    "billing",
		"ModulePath": "example.com/billing",
	})
	if err != nil {
		t.Fatalf("RenderDir returned error: %v", err)
	}

	readmePath := filepath.Join(destination, "billing", "README.md")
	readme, err := os.ReadFile(readmePath)
	if err != nil {
		t.Fatalf("expected rendered README at %s: %v", readmePath, err)
	}

	if got := string(readme); !strings.Contains(got, "# billing") || !strings.Contains(got, "example.com/billing") {
		t.Fatalf("rendered README did not contain expected values:\n%s", got)
	}

	mainPath := filepath.Join(destination, "billing", "cmd", "server", "main.go")
	if _, err := os.Stat(mainPath); err != nil {
		t.Fatalf("expected rendered main.go at %s: %v", mainPath, err)
	}
}

func TestRenderDirFailsOnMissingData(t *testing.T) {
	source := fstest.MapFS{
		"app/README.md.tmpl": {
			Data: []byte("# {{ .Missing }}\n"),
		},
	}

	err := NewRenderer(source).RenderDir("app", t.TempDir(), TemplateData{})
	if err == nil {
		t.Fatal("expected missing template data to return an error")
	}
}
