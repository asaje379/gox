package taskgen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerateTask(t *testing.T) {
	appDir := fakeApp(t)
	if err := Generate(Options{AppDir: appDir, Name: "SendWelcomeEmail"}); err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}

	task := readFile(t, filepath.Join(appDir, "internal", "tasks", "send_welcome_email", "task.go"))
	if !strings.Contains(task, `const Name = "send_welcome_email"`) {
		t.Fatalf("expected generated task name:\n%s", task)
	}

	worker := readFile(t, filepath.Join(appDir, "cmd", "worker", "main.go"))
	if !strings.Contains(worker, `"example.com/app/internal/tasks/send_welcome_email"`) {
		t.Fatalf("expected task import:\n%s", worker)
	}
	if !strings.Contains(worker, "send_welcome_email.Register(registry)") {
		t.Fatalf("expected task registration:\n%s", worker)
	}
}

func fakeApp(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "go.mod"), "module example.com/app\n")
	writeFile(t, filepath.Join(dir, "cmd", "worker", "main.go"), `package main

import (
	// goadminx:task-imports
)

func main() {
	registry := "registry"
	_ = registry
	// goadminx:task-registrations
}
`)
	return dir
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	payload, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(payload)
}
