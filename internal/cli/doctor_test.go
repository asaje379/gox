package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDoctorCommandReportsIssues(t *testing.T) {
	root := t.TempDir()
	writeCLITestFile(t, root, "go.mod", "module example.com/app\n")

	var out bytes.Buffer
	cmd := NewRootCommand()
	if err := executeForTest(cmd, &out, "doctor", "--app-dir", root, "--scope", "auth"); err != nil {
		t.Fatalf("doctor returned error: %v", err)
	}

	got := out.String()
	if !strings.Contains(got, "Doctor report") || !strings.Contains(got, "structure.missing_file") {
		t.Fatalf("unexpected doctor output:\n%s", got)
	}
}

func TestDoctorCommandJSON(t *testing.T) {
	root := t.TempDir()
	writeCLITestFile(t, root, "go.mod", "module example.com/app\n")

	var out bytes.Buffer
	cmd := NewRootCommand()
	if err := executeForTest(cmd, &out, "doctor", "--app-dir", root, "--json"); err != nil {
		t.Fatalf("doctor returned error: %v", err)
	}
	if !strings.Contains(out.String(), `"prompt_version": "doctor/v1"`) {
		t.Fatalf("unexpected json output:\n%s", out.String())
	}
}

func TestDoctorFixRequiresConfirmation(t *testing.T) {
	root := t.TempDir()
	writeCLITestFile(t, root, "go.mod", "module example.com/app\n")

	var out bytes.Buffer
	cmd := NewRootCommand()
	cmd.SetIn(strings.NewReader("n\n"))
	if err := executeForTest(cmd, &out, "doctor", "--app-dir", root, "--scope", "auth", "--fix"); err != nil {
		t.Fatalf("doctor returned error: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, ".env.example")); !os.IsNotExist(err) {
		t.Fatal("expected rejected fix to leave files unchanged")
	}
	if !strings.Contains(out.String(), "Proposed diff:") || !strings.Contains(out.String(), "No changes written.") {
		t.Fatalf("unexpected fix output:\n%s", out.String())
	}
}

func writeCLITestFile(t *testing.T, root, path, content string) {
	t.Helper()
	fullPath := filepath.Join(root, path)
	if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(fullPath, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
