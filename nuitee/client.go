// Package nuitee provides a Go client for the Nuitee Connect (LiteAPI) Flight Search APIs.
package nuitee

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	// DefaultBaseURL is the Nuitee Connect / LiteAPI v3.0 base URL.
	DefaultBaseURL = "https://api.liteapi.travel/v3.0"

	// DefaultUserAgent is sent on requests unless overridden with WithUserAgent.
	DefaultUserAgent = "flight-searcher-nuitee-go/1.0"

	apiKeyHeader = "X-API-Key"
)

// Client communicates with the Nuitee Connect Flights APIs.
type Client struct {
	baseURL          string
	apiKey           string
	userAgent        string
	httpClient       *http.Client
	streamHTTPClient *http.Client
	customHTTPClient bool
}

// Option configures a Client.
type Option func(*Client)

// WithBaseURL overrides the API base URL (defaults to DefaultBaseURL).
func WithBaseURL(baseURL string) Option {
	return func(c *Client) {
		if trimmed := strings.TrimRight(strings.TrimSpace(baseURL), "/"); trimmed != "" {
			c.baseURL = trimmed
		}
	}
}

// WithHTTPClient overrides the HTTP client used for both standard JSON requests and SSE streams.
func WithHTTPClient(httpClient *http.Client) Option {
	return func(c *Client) {
		if httpClient != nil {
			c.httpClient = httpClient
			c.streamHTTPClient = httpClient
			c.customHTTPClient = true
		}
	}
}

// WithUserAgent overrides the User-Agent header sent on requests.
func WithUserAgent(userAgent string) Option {
	return func(c *Client) {
		if trimmed := strings.TrimSpace(userAgent); trimmed != "" {
			c.userAgent = trimmed
		}
	}
}

// NewClient creates a new Nuitee Flights API client authenticated with apiKey.
func NewClient(apiKey string, opts ...Option) (*Client, error) {
	if strings.TrimSpace(apiKey) == "" {
		return nil, errors.New("nuitee: api key is required")
	}

	c := &Client{
		baseURL:   DefaultBaseURL,
		apiKey:    apiKey,
		userAgent: DefaultUserAgent,
		httpClient: &http.Client{
			Timeout: 60 * time.Second,
		},
		streamHTTPClient: &http.Client{
			Timeout: 0,
		},
	}
	for _, opt := range opts {
		if opt != nil {
			opt(c)
		}
	}
	return c, nil
}

// ErrorDetail represents the inner `error` object returned by Nuitee API error responses.
type ErrorDetail struct {
	Code        int    `json:"code"`
	Message     string `json:"message"`
	Description string `json:"description,omitempty"`
	Key         string `json:"key,omitempty"`
}

// APIError represents a non-2xx HTTP error response from the Nuitee API.
type APIError struct {
	StatusCode int          `json:"-"`
	Detail     *ErrorDetail `json:"error,omitempty"`
	RawBody    string       `json:"-"`
}

// Error implements the error interface.
func (e *APIError) Error() string {
	if e == nil {
		return "<nil>"
	}
	if e.Detail != nil {
		var b strings.Builder
		fmt.Fprintf(&b, "nuitee API error (http %d, code %d): %s", e.StatusCode, e.Detail.Code, e.Detail.Message)
		if e.Detail.Description != "" && e.Detail.Description != e.Detail.Message {
			fmt.Fprintf(&b, ": %s", e.Detail.Description)
		}
		if e.Detail.Key != "" {
			fmt.Fprintf(&b, " (key: %s)", e.Detail.Key)
		}
		return b.String()
	}
	if e.RawBody != "" {
		return fmt.Sprintf("nuitee API error (http %d): %s", e.StatusCode, e.RawBody)
	}
	return fmt.Sprintf("nuitee API error (http %d)", e.StatusCode)
}

func (c *Client) newRequest(ctx context.Context, method, path string, query url.Values, body any, accept string) (*http.Request, error) {
	var bodyReader io.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("nuitee: marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(payload)
	}

	fullURL := c.baseURL + path
	if len(query) > 0 {
		fullURL += "?" + query.Encode()
	}

	req, err := http.NewRequestWithContext(ctx, method, fullURL, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("nuitee: build request: %w", err)
	}

	req.Header.Set(apiKeyHeader, c.apiKey)
	if c.userAgent != "" {
		req.Header.Set("User-Agent", c.userAgent)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if accept != "" {
		req.Header.Set("Accept", accept)
	}
	return req, nil
}

func (c *Client) doJSON(ctx context.Context, method, path string, query url.Values, reqBody, respBody any) error {
	req, err := c.newRequest(ctx, method, path, query, reqBody, "application/json")
	if err != nil {
		return err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("nuitee: execute request: %w", err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("nuitee: read response body: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return parseAPIError(resp.StatusCode, raw)
	}

	if respBody == nil || len(bytes.TrimSpace(raw)) == 0 {
		return nil
	}

	if err := json.Unmarshal(raw, respBody); err != nil {
		return fmt.Errorf("nuitee: decode response body: %w", err)
	}
	return nil
}

func (c *Client) doSSE(ctx context.Context, method, path string, reqBody any) (*http.Response, error) {
	req, err := c.newRequest(ctx, method, path, nil, reqBody, "text/event-stream")
	if err != nil {
		return nil, err
	}

	resp, err := c.streamHTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("nuitee: execute SSE request: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		defer resp.Body.Close()
		raw, _ := io.ReadAll(resp.Body)
		return nil, parseAPIError(resp.StatusCode, raw)
	}

	return resp, nil
}

func parseAPIError(statusCode int, raw []byte) error {
	apiErr := &APIError{
		StatusCode: statusCode,
		RawBody:    strings.TrimSpace(string(raw)),
	}
	if len(raw) > 0 {
		var envelope struct {
			Error *ErrorDetail `json:"error"`
		}
		if err := json.Unmarshal(raw, &envelope); err == nil && envelope.Error != nil {
			apiErr.Detail = envelope.Error
		}
	}
	return apiErr
}
