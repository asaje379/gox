package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCreateTaskCommand(t *testing.T) {
	appDir := fakeTaskCLIApp(t)
	var out bytes.Buffer

	cmd := NewRootCommand()
	if err := executeForTest(cmd, &out, "create", "task", "SendWelcomeEmail", "--app-dir", appDir); err != nil {
		t.Fatalf("create task returned error: %v", err)
	}

	if _, err := os.Stat(filepath.Join(appDir, "internal", "tasks", "send_welcome_email", "task.go")); err != nil {
		t.Fatalf("expected generated task: %v", err)
	}
	worker, err := os.ReadFile(filepath.Join(appDir, "cmd", "worker", "main.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(worker), "send_welcome_email.Register(registry)") {
		t.Fatalf("expected worker task registration:\n%s", string(worker))
	}
}

func fakeTaskCLIApp(t *testing.T) string {
	t.Helper()
	appDir := t.TempDir()
	writeCLIFile(t, filepath.Join(appDir, "go.mod"), "module example.com/app\n")
	writeCLIFile(t, filepath.Join(appDir, "cmd", "worker", "main.go"), `package main

import (
	// goadminx:task-imports
)

func main() {
	registry := "registry"
	_ = registry
	// goadminx:task-registrations
}
`)
	return appDir
}
