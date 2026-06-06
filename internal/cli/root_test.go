package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestRootCommandHelp(t *testing.T) {
	var out bytes.Buffer
	cmd := NewRootCommand()

	if err := executeForTest(cmd, &out, "--help"); err != nil {
		t.Fatalf("expected help to execute without error: %v", err)
	}

	got := out.String()
	for _, want := range []string{
		"Generate production-ready Go admin backends",
		"create",
		"doctor",
		"health",
		"web",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("expected help output to contain %q, got:\n%s", want, got)
		}
	}
}

func TestRootCommandVersion(t *testing.T) {
	var out bytes.Buffer
	cmd := NewRootCommand()

	if err := executeForTest(cmd, &out, "--version"); err != nil {
		t.Fatalf("expected version to execute without error: %v", err)
	}

	if !strings.Contains(out.String(), version) {
		t.Fatalf("expected version output to contain %q, got %q", version, out.String())
	}
}
