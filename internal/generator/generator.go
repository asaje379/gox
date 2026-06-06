package generator

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"text/template"
)

type TemplateData map[string]any

type Renderer struct {
	source fs.FS
}

func NewRenderer(source fs.FS) *Renderer {
	return &Renderer{source: source}
}

func (r *Renderer) RenderDir(templateRoot, destination string, data TemplateData) error {
	return fs.WalkDir(r.source, templateRoot, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		rel, err := filepath.Rel(templateRoot, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}

		targetRel, err := renderString(strings.TrimSuffix(rel, ".tmpl"), data)
		if err != nil {
			return fmt.Errorf("render target path %q: %w", rel, err)
		}
		target := filepath.Join(destination, targetRel)

		if entry.IsDir() {
			return os.MkdirAll(target, 0o755)
		}

		content, err := fs.ReadFile(r.source, path)
		if err != nil {
			return err
		}

		rendered, err := renderString(string(content), data)
		if err != nil {
			return fmt.Errorf("render template %q: %w", path, err)
		}

		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}

		return os.WriteFile(target, []byte(rendered), 0o644)
	})
}

func renderString(input string, data TemplateData) (string, error) {
	tmpl, err := template.New("template").Option("missingkey=error").Parse(input)
	if err != nil {
		return "", err
	}

	var output bytes.Buffer
	if err := tmpl.Execute(&output, data); err != nil {
		return "", err
	}

	return output.String(), nil
}
