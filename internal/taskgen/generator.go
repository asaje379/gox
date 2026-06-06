package taskgen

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
	AppDir     string
	ModulePath string
	Name       string
}

type Spec struct {
	Name    string
	Package string
	JobName string
}

func Generate(options Options) error {
	if options.AppDir == "" {
		options.AppDir = "."
	}
	if options.ModulePath == "" {
		modulePath, err := readModulePath(options.AppDir)
		if err != nil {
			return err
		}
		options.ModulePath = modulePath
	}
	spec := NewSpec(options.Name)
	if spec.Name == "" {
		return fmt.Errorf("task name is required")
	}
	options.Name = spec.Name

	taskDir := filepath.Join(options.AppDir, "internal", "tasks", spec.Package)
	for name, tmpl := range map[string]string{
		"task.go":      taskTemplate,
		"task_test.go": taskTestTemplate,
	} {
		if err := renderFile(filepath.Join(taskDir, name), tmpl, options, spec); err != nil {
			return err
		}
	}

	if err := insertOnce(
		filepath.Join(options.AppDir, "cmd", "worker", "main.go"),
		"// goadminx:task-imports",
		fmt.Sprintf("\t\"%s/internal/tasks/%s\"\n", options.ModulePath, spec.Package),
	); err != nil {
		return err
	}
	if err := insertOnce(
		filepath.Join(options.AppDir, "cmd", "worker", "main.go"),
		"// goadminx:task-registrations",
		fmt.Sprintf("\t%s.Register(registry)\n", spec.Package),
	); err != nil {
		return err
	}

	return gofmtFiles(
		filepath.Join(taskDir, "task.go"),
		filepath.Join(taskDir, "task_test.go"),
		filepath.Join(options.AppDir, "cmd", "worker", "main.go"),
	)
}

func NewSpec(name string) Spec {
	exported := exportName(name)
	return Spec{
		Name:    exported,
		Package: packageName(exported),
		JobName: snakeName(exported),
	}
}

func readModulePath(appDir string) (string, error) {
	payload, err := os.ReadFile(filepath.Join(appDir, "go.mod"))
	if err != nil {
		return "", err
	}
	for _, line := range strings.Split(string(payload), "\n") {
		if strings.HasPrefix(line, "module ") {
			return strings.TrimSpace(strings.TrimPrefix(line, "module ")), nil
		}
	}
	return "", fmt.Errorf("module path not found in go.mod")
}

func renderFile(path, tmpl string, options Options, spec Spec) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	rendered, err := render(tmpl, options, spec)
	if err != nil {
		return err
	}
	return os.WriteFile(path, []byte(rendered), 0o644)
}

func render(tmpl string, options Options, spec Spec) (string, error) {
	parsed, err := template.New("task").Parse(tmpl)
	if err != nil {
		return "", err
	}
	var out bytes.Buffer
	if err := parsed.Execute(&out, map[string]any{"Options": options, "Spec": spec}); err != nil {
		return "", err
	}
	return out.String(), nil
}

func insertOnce(path, marker, insertion string) error {
	payload, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	content := string(payload)
	if strings.Contains(content, insertion) {
		return nil
	}
	if !strings.Contains(content, marker) {
		return fmt.Errorf("marker %q not found in %s", marker, path)
	}
	content = strings.Replace(content, marker, insertion+"\t"+marker, 1)
	return os.WriteFile(path, []byte(content), 0o644)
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
	parts := strings.FieldsFunc(value, func(r rune) bool {
		return r == '_' || r == '-' || r == ' '
	})
	if len(parts) == 1 {
		runes := []rune(parts[0])
		if len(runes) == 0 {
			return ""
		}
		runes[0] = unicode.ToUpper(runes[0])
		return string(runes)
	}
	for i, part := range parts {
		if part == "" {
			continue
		}
		runes := []rune(strings.ToLower(part))
		runes[0] = unicode.ToUpper(runes[0])
		parts[i] = string(runes)
	}
	return strings.Join(parts, "")
}

func packageName(value string) string {
	return strings.ToLower(snakeName(value))
}

func snakeName(value string) string {
	var out []rune
	for i, r := range value {
		if unicode.IsUpper(r) && i > 0 {
			out = append(out, '_')
		}
		if r == '-' || r == ' ' {
			out = append(out, '_')
			continue
		}
		out = append(out, unicode.ToLower(r))
	}
	return strings.Trim(strings.Join(strings.FieldsFunc(string(out), func(r rune) bool { return r == '_' }), "_"), "_")
}

const taskTemplate = `package {{ .Spec.Package }}

import (
	"context"
	"encoding/json"
	"log/slog"

	"{{ .Options.ModulePath }}/internal/queue"
)

const Name = "{{ .Spec.JobName }}"

type Payload struct {
	Email string ` + "`json:\"email\"`" + `
}

func Register(registry *queue.Registry) {
	registry.Register(queue.Handler{Name: Name, Handle: Handle})
}

func Handle(ctx context.Context, job queue.Job) error {
	var payload Payload
	if len(job.Payload) > 0 {
		if err := json.Unmarshal(job.Payload, &payload); err != nil {
			return err
		}
	}
	slog.Default().InfoContext(ctx, "handled job", "job", Name, "job_id", job.ID, "email", payload.Email)
	return nil
}
`

const taskTestTemplate = `package {{ .Spec.Package }}

import (
	"context"
	"encoding/json"
	"testing"

	"{{ .Options.ModulePath }}/internal/queue"
)

func TestHandle(t *testing.T) {
	payload, err := json.Marshal(Payload{Email: "team@example.com"})
	if err != nil {
		t.Fatal(err)
	}
	if err := Handle(context.Background(), queue.Job{ID: "job_1", Name: Name, Payload: payload}); err != nil {
		t.Fatal(err)
	}
}

func TestRegister(t *testing.T) {
	registry := queue.NewRegistry()
	Register(registry)
	if _, ok := registry.Handler(Name); !ok {
		t.Fatalf("expected task %s to be registered", Name)
	}
}
`
