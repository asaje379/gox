package healthcheck

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Result struct {
	Healthy bool            `json:"healthy"`
	Ready   bool            `json:"ready"`
	BaseURL string          `json:"base_url"`
	Checks  json.RawMessage `json:"checks,omitempty"`
}

type Client struct {
	httpClient *http.Client
}

func NewClient(httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 5 * time.Second}
	}
	return &Client{httpClient: httpClient}
}

func (c *Client) Check(ctx context.Context, baseURL string) (Result, error) {
	normalized, err := normalizeBaseURL(baseURL)
	if err != nil {
		return Result{}, err
	}

	result := Result{BaseURL: normalized}

	healthStatus, _, err := c.get(ctx, normalized+"/healthz")
	if err != nil {
		return result, err
	}
	result.Healthy = healthStatus >= http.StatusOK && healthStatus < http.StatusMultipleChoices

	readyStatus, body, err := c.get(ctx, normalized+"/readyz")
	if err != nil {
		return result, err
	}
	result.Ready = readyStatus >= http.StatusOK && readyStatus < http.StatusMultipleChoices
	result.Checks = json.RawMessage(body)

	if !result.Healthy || !result.Ready {
		return result, fmt.Errorf("application is not ready")
	}

	return result, nil
}

func (c *Client) Wait(ctx context.Context, baseURL string, interval time.Duration) (Result, error) {
	if interval <= 0 {
		interval = time.Second
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	var last Result
	var lastErr error
	for {
		result, err := c.Check(ctx, baseURL)
		if err == nil {
			return result, nil
		}
		last = result
		lastErr = err

		select {
		case <-ctx.Done():
			if lastErr != nil {
				return last, lastErr
			}
			return last, ctx.Err()
		case <-ticker.C:
		}
	}
}

func (c *Client) get(ctx context.Context, endpoint string) (int, []byte, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return 0, nil, err
	}

	response, err := c.httpClient.Do(request)
	if err != nil {
		return 0, nil, err
	}
	defer response.Body.Close()

	var body json.RawMessage
	if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
		body = nil
	}

	return response.StatusCode, body, nil
}

func normalizeBaseURL(rawURL string) (string, error) {
	if rawURL == "" {
		rawURL = "http://localhost:8080"
	}
	if !strings.HasPrefix(rawURL, "http://") && !strings.HasPrefix(rawURL, "https://") {
		rawURL = "http://" + rawURL
	}

	parsed, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}
	if parsed.Host == "" {
		return "", fmt.Errorf("invalid base URL %q", rawURL)
	}

	parsed.Path = strings.TrimRight(parsed.Path, "/")
	parsed.RawQuery = ""
	parsed.Fragment = ""
	return strings.TrimRight(parsed.String(), "/"), nil
}
