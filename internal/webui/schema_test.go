package webui

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestDefaultSchemaContainsCreateApp(t *testing.T) {
	ids := CommandIDs(DefaultSchema())
	if !reflect.DeepEqual(ids, []string{"create-admin-user", "create-app", "create-crud", "create-exporter", "create-importer", "create-model", "create-task", "doctor", "health", "migrate", "serve"}) {
		t.Fatalf("unexpected command ids: %+v", ids)
	}
}

func TestBuildCommandBuildsCreateApp(t *testing.T) {
	result, err := BuildCommand(DefaultSchema(), CommandRequest{
		CommandID: "create-app",
		Values: map[string]string{
			"name":   "billing",
			"module": "example.com/billing",
			"output": "/tmp/apps",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"create", "app", "billing", "--module", "example.com/billing", "--output", "/tmp/apps"}
	if !reflect.DeepEqual(result.Args, want) {
		t.Fatalf("unexpected args: %+v", result.Args)
	}
	if !result.RequiresConfirmation {
		t.Fatal("expected create app to require confirmation")
	}
	if !strings.Contains(result.Command, "gox create app billing") {
		t.Fatalf("unexpected command string %q", result.Command)
	}
}

func TestBuildConfirmedCommandRejectsUnconfirmedSensitiveCommand(t *testing.T) {
	_, err := BuildConfirmedCommand(DefaultSchema(), CommandRequest{
		CommandID: "create-app",
		Values:    map[string]string{"name": "billing"},
	})
	if !errors.Is(err, ErrConfirmationRequired) {
		t.Fatalf("expected confirmation error, got %v", err)
	}
}

func TestBuildCommandRequiresArguments(t *testing.T) {
	_, err := BuildCommand(DefaultSchema(), CommandRequest{CommandID: "create-model"})
	if err == nil {
		t.Fatal("expected missing required argument to fail")
	}
}
