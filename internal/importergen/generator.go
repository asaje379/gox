package importergen

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"text/template"
	"unicode"
)

type Options struct {
	AppDir  string
	Name    string
	Sources []string
}

type Spec struct {
	Name    string
	Package string
	Route   string
	Sources []string
}

func Generate(options Options) error {
	if options.AppDir == "" {
		options.AppDir = "."
	}
	spec := NewSpec(options.Name, options.Sources)
	if spec.Name == "" {
		return fmt.Errorf("importer name is required")
	}
	path := filepath.Join(options.AppDir, "internal", "importers", spec.Package, "importer.go")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	rendered, err := render(importerTemplate, spec)
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, []byte(rendered), 0o644); err != nil {
		return err
	}
	return gofmtFiles(path)
}

func NewSpec(name string, sources []string) Spec {
	if len(sources) == 0 {
		sources = []string{"csv"}
	}
	normalized := make([]string, 0, len(sources))
	for _, source := range sources {
		for _, part := range strings.Split(source, ",") {
			part = strings.ToLower(strings.TrimSpace(part))
			if part != "" {
				normalized = append(normalized, part)
			}
		}
	}
	exported := exportName(name)
	return Spec{Name: exported, Package: packageName(exported), Route: packageName(exported), Sources: normalized}
}

func render(tmpl string, spec Spec) (string, error) {
	parsed, err := template.New("importer").Parse(tmpl)
	if err != nil {
		return "", err
	}
	var out bytes.Buffer
	if err := parsed.Execute(&out, spec); err != nil {
		return "", err
	}
	return out.String(), nil
}

func gofmtFiles(paths ...string) error {
	args := append([]string{"-w"}, paths...)
	cmd := exec.Command("gofmt", args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("gofmt failed: %w: %s", err, string(output))
	}
	return nil
}

func exportName(value string) string {
	parts := strings.FieldsFunc(value, func(r rune) bool { return r == '_' || r == '-' || r == ' ' })
	if len(parts) == 1 {
		runes := []rune(parts[0])
		if len(runes) == 0 {
			return ""
		}
		runes[0] = unicode.ToUpper(runes[0])
		return string(runes)
	}
	for i, part := range parts {
		runes := []rune(strings.ToLower(part))
		if len(runes) == 0 {
			continue
		}
		runes[0] = unicode.ToUpper(runes[0])
		parts[i] = string(runes)
	}
	return strings.Join(parts, "")
}

func packageName(value string) string {
	var out []rune
	for i, r := range value {
		if unicode.IsUpper(r) && i > 0 {
			out = append(out, '_')
		}
		out = append(out, unicode.ToLower(r))
	}
	return strings.Trim(string(out), "_")
}

const importerTemplate = `package {{ .Package }}

var Resource = "{{ .Route }}"

var Sources = []string{
{{- range .Sources }}
	"{{ . }}",
{{- end }}
}
`
