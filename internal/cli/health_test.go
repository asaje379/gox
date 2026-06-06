package cli

import (
	"bytes"
	"strings"
	"testing"

	"context"
	"time"

	"github.com/asaje379/gox/internal/healthcheck"
)

func TestHealthCommandChecksApplication(t *testing.T) {
	restore := replaceHealthClient(fakeHealthClient{
		result: healthcheck.Result{Healthy: true, Ready: true, BaseURL: "http://app.test"},
	})
	defer restore()

	var out bytes.Buffer
	cmd := NewRootCommand()
	err := executeForTest(cmd, &out, "health", "--addr", "http://app.test")
	if err != nil {
		t.Fatalf("health command returned error: %v", err)
	}

	if !strings.Contains(out.String(), "Application ready") {
		t.Fatalf("expected ready output, got %q", out.String())
	}
}

func TestHealthCommandJSON(t *testing.T) {
	restore := replaceHealthClient(fakeHealthClient{
		result: healthcheck.Result{Healthy: true, Ready: true, BaseURL: "http://app.test"},
	})
	defer restore()

	var out bytes.Buffer
	cmd := NewRootCommand()
	err := executeForTest(cmd, &out, "health", "--addr", "http://app.test", "--json")
	if err != nil {
		t.Fatalf("health command returned error: %v", err)
	}

	if !strings.Contains(out.String(), `"ready": true`) {
		t.Fatalf("expected JSON ready output, got %q", out.String())
	}
}

func TestHealthCommandWait(t *testing.T) {
	waitCalled := false
	client := fakeHealthClient{
		result:     healthcheck.Result{Healthy: true, Ready: true, BaseURL: "http://app.test"},
		waitCalled: &waitCalled,
	}
	restore := replaceHealthClient(client)
	defer restore()

	var out bytes.Buffer
	cmd := NewRootCommand()
	err := executeForTest(cmd, &out, "health", "--addr", "http://app.test", "--wait", "--timeout", "1s")
	if err != nil {
		t.Fatalf("health command returned error: %v", err)
	}

	if !strings.Contains(out.String(), "Application ready") {
		t.Fatalf("expected ready output, got %q", out.String())
	}
	if !waitCalled {
		t.Fatal("expected health command to call Wait when --wait is provided")
	}
}

type fakeHealthClient struct {
	result     healthcheck.Result
	err        error
	waitCalled *bool
}

func (f fakeHealthClient) Check(context.Context, string) (healthcheck.Result, error) {
	return f.result, f.err
}

func (f fakeHealthClient) Wait(context.Context, string, time.Duration) (healthcheck.Result, error) {
	if f.waitCalled != nil {
		*f.waitCalled = true
	}
	return f.result, f.err
}

func replaceHealthClient(client fakeHealthClient) func() {
	original := newHealthClient
	newHealthClient = func() healthClient {
		return client
	}
	return func() {
		newHealthClient = original
	}
}
