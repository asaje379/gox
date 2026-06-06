package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestCreateAdminUserRequiresCredentials(t *testing.T) {
	var out bytes.Buffer
	cmd := NewRootCommand()

	err := executeForTest(cmd, &out, "create", "admin-user")
	if err == nil {
		t.Fatal("expected missing required flags to return an error")
	}
	if !strings.Contains(err.Error(), "required flag") {
		t.Fatalf("expected required flag error, got %v", err)
	}
}
