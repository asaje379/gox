package webui

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type fakeRunner struct {
	args []string
}

func (r *fakeRunner) Run(_ context.Context, args []string, emit func(LogEvent)) error {
	r.args = append([]string(nil), args...)
	emit(LogEvent{Stream: "stdout", Message: "created"})
	return nil
}

func TestServerSchemaAndCommandEndpoints(t *testing.T) {
	server := NewServer(DefaultSchema(), &fakeRunner{})

	schemaResponse := httptest.NewRecorder()
	server.Handler().ServeHTTP(schemaResponse, httptest.NewRequest(http.MethodGet, "/api/schema", nil))
	if schemaResponse.Code != http.StatusOK {
		t.Fatalf("expected schema status 200, got %d", schemaResponse.Code)
	}
	if !strings.Contains(schemaResponse.Body.String(), "create-app") {
		t.Fatalf("unexpected schema body: %s", schemaResponse.Body.String())
	}

	body := bytes.NewBufferString(`{"command_id":"create-app","values":{"name":"billing"}}`)
	commandResponse := httptest.NewRecorder()
	server.Handler().ServeHTTP(commandResponse, httptest.NewRequest(http.MethodPost, "/api/command", body))
	if commandResponse.Code != http.StatusOK {
		t.Fatalf("expected command status 200, got %d", commandResponse.Code)
	}
	var result CommandResult
	if err := json.Unmarshal(commandResponse.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Command != "gox create app billing" {
		t.Fatalf("unexpected command %q", result.Command)
	}
}

func TestServerRunStreamsLogsAndRequiresConfirmation(t *testing.T) {
	runner := &fakeRunner{}
	server := NewServer(DefaultSchema(), runner)

	unconfirmed := httptest.NewRecorder()
	server.Handler().ServeHTTP(unconfirmed, httptest.NewRequest(http.MethodPost, "/api/run", bytes.NewBufferString(`{"command_id":"create-app","values":{"name":"billing"}}`)))
	if unconfirmed.Code != http.StatusConflict {
		t.Fatalf("expected confirmation status 409, got %d", unconfirmed.Code)
	}

	confirmed := httptest.NewRecorder()
	server.Handler().ServeHTTP(confirmed, httptest.NewRequest(http.MethodPost, "/api/run", bytes.NewBufferString(`{"command_id":"create-app","values":{"name":"billing"},"confirmed":true}`)))
	if confirmed.Code != http.StatusOK {
		t.Fatalf("expected run status 200, got %d", confirmed.Code)
	}
	if !strings.Contains(confirmed.Body.String(), "event: log") || !strings.Contains(confirmed.Body.String(), "created") {
		t.Fatalf("expected streamed log event, got:\n%s", confirmed.Body.String())
	}
	if strings.Join(runner.args, " ") != "create app billing" {
		t.Fatalf("unexpected runner args: %+v", runner.args)
	}
}
