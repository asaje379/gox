package healthcheck

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"testing"
	"time"
)

func TestClientCheckReady(t *testing.T) {
	httpClient := &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		switch request.URL.Path {
		case "/healthz":
			return jsonResponse(http.StatusOK, `{"status":"ok"}`), nil
		case "/readyz":
			return jsonResponse(http.StatusOK, `{"status":"ready","checks":[]}`), nil
		default:
			return jsonResponse(http.StatusNotFound, `{}`), nil
		}
	})}

	result, err := NewClient(httpClient).Check(context.Background(), "http://app.test")
	if err != nil {
		t.Fatalf("Check returned error: %v", err)
	}
	if !result.Healthy || !result.Ready {
		t.Fatalf("expected healthy and ready result: %+v", result)
	}
}

func TestClientCheckNotReady(t *testing.T) {
	httpClient := &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		switch request.URL.Path {
		case "/healthz":
			return jsonResponse(http.StatusOK, `{"status":"ok"}`), nil
		case "/readyz":
			return jsonResponse(http.StatusServiceUnavailable, `{"status":"not_ready","checks":[]}`), nil
		default:
			return jsonResponse(http.StatusNotFound, `{}`), nil
		}
	})}

	result, err := NewClient(httpClient).Check(context.Background(), "http://app.test")
	if err == nil {
		t.Fatal("expected not ready response to return an error")
	}
	if !result.Healthy || result.Ready {
		t.Fatalf("expected healthy but not ready result: %+v", result)
	}
}

func TestClientWaitEventuallyReady(t *testing.T) {
	requests := 0
	httpClient := &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		if request.URL.Path == "/healthz" {
			return jsonResponse(http.StatusOK, `{"status":"ok"}`), nil
		}

		requests++
		if requests < 2 {
			return jsonResponse(http.StatusServiceUnavailable, `{"status":"not_ready","checks":[]}`), nil
		}

		return jsonResponse(http.StatusOK, `{"status":"ready","checks":[]}`), nil
	})}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	result, err := NewClient(httpClient).Wait(ctx, "http://app.test", time.Millisecond)
	if err != nil {
		t.Fatalf("Wait returned error: %v", err)
	}
	if !result.Ready {
		t.Fatalf("expected ready result: %+v", result)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (fn roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return fn(request)
}

func jsonResponse(status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Header:     make(http.Header),
		Body:       io.NopCloser(bytes.NewBufferString(body)),
	}
}
