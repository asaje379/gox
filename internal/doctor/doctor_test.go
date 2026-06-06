package doctor

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunReportsMissingStructureWithoutWriting(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "go.mod", "module example.com/app\n")

	report, err := Run(context.Background(), Options{Root: root, Scope: "auth"})
	if err != nil {
		t.Fatal(err)
	}
	if report.Healthy {
		t.Fatal("expected missing files to make the report unhealthy")
	}
	if report.Context.ModulePath != "example.com/app" {
		t.Fatalf("unexpected module path %q", report.Context.ModulePath)
	}
	if _, err := os.Stat(filepath.Join(root, ".env.example")); !os.IsNotExist(err) {
		t.Fatal("doctor report should not write fixes by default")
	}
	if len(report.Fixes) == 0 {
		t.Fatal("expected an automatic fix plan for .env.example")
	}
}

func TestDiffAndApplyFixes(t *testing.T) {
	root := t.TempDir()
	fixes := []Fix{{Path: ".env.example", Content: "APP_ENV=local\n", Reason: "test"}}

	diff := Diff(fixes)
	if !strings.Contains(diff, "+++ .env.example") || !strings.Contains(diff, "+APP_ENV=local") {
		t.Fatalf("unexpected diff:\n%s", diff)
	}
	if err := ApplyFixes(root, fixes); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(filepath.Join(root, ".env.example"))
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != "APP_ENV=local\n" {
		t.Fatalf("unexpected fixed content %q", string(content))
	}
}

func TestRunReadsErrorSignals(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "go.mod", "module example.com/app\n")
	writeFile(t, root, "errors.log", "GET /api/auth/login status=500\nGET /healthz status=200\npanic in queue worker\n")

	report, err := Run(context.Background(), Options{Root: root, Scope: "queue", ErrorsPath: "errors.log"})
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Context.ErrorSignals) != 2 {
		t.Fatalf("expected two error signals, got %+v", report.Context.ErrorSignals)
	}
	foundRuntimeIssue := false
	for _, issue := range report.Issues {
		if issue.ID == "runtime.error_signal" {
			foundRuntimeIssue = true
		}
	}
	if !foundRuntimeIssue {
		t.Fatal("expected runtime issue from error signals")
	}
}

func TestRunRejectsUnknownScope(t *testing.T) {
	_, err := Run(context.Background(), Options{Root: t.TempDir(), Scope: "billing"})
	if err == nil {
		t.Fatal("expected unknown scope to fail")
	}
}

func writeFile(t *testing.T, root, path, content string) {
	t.Helper()
	fullPath := filepath.Join(root, path)
	if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(fullPath, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
