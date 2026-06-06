package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestWebCommandHelp(t *testing.T) {
	var out bytes.Buffer
	cmd := NewRootCommand()
	if err := executeForTest(cmd, &out, "web", "--help"); err != nil {
		t.Fatalf("expected web help to execute without error: %v", err)
	}
	if !strings.Contains(out.String(), "Run the local GoAdminX web command builder") {
		t.Fatalf("unexpected help output:\n%s", out.String())
	}
}
