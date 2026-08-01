package firefly

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	DefaultBasePath = "/api/v1"
	userAgent       = "firefly-mcp/0.1.0"
)

type Client struct {
	baseURL  string
	basePath string
	token    string
	http     *http.Client
}

type Option func(*Client)

func WithHTTPClient(c *http.Client) Option {
	return func(cl *Client) { cl.http = c }
}

func WithBasePath(p string) Option {
	return func(cl *Client) { cl.basePath = strings.TrimSuffix(p, "/") }
}

func NewClient(rawURL, token string, opts ...Option) (*Client, error) {
	if rawURL == "" {
		return nil, fmt.Errorf("firefly url is required")
	}
	if token == "" {
		return nil, fmt.Errorf("firefly token is required")
	}
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, fmt.Errorf("invalid firefly url %q: %w", rawURL, err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return nil, fmt.Errorf("invalid firefly url %q: scheme must be http or https", rawURL)
	}

	c := &Client{
		baseURL:  strings.TrimSuffix(rawURL, "/"),
		basePath: DefaultBasePath,
		token:    token,
		http: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
	for _, opt := range opts {
		opt(c)
	}
	return c, nil
}

type APIError struct {
	StatusCode int               `json:"-"`
	Message    string            `json:"message"`
	Exception  string            `json:"exception"`
	Errors     map[string]string `json:"errors"`
	Raw        string            `json:"-"`
}

func (e *APIError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("firefly API error: http %d: %s", e.StatusCode, e.Message)
	}
	return fmt.Sprintf("firefly API error: http %d: %s", e.StatusCode, e.Raw)
}

type ListOptions struct {
	Page  int
	Limit int
}

func (o ListOptions) query() url.Values {
	q := url.Values{}
	if o.Page > 0 {
		q.Set("page", fmt.Sprintf("%d", o.Page))
	}
	if o.Limit > 0 {
		q.Set("limit", fmt.Sprintf("%d", o.Limit))
	}
	return q
}

func (c *Client) newRequest(ctx context.Context, method, path string, query url.Values, body any) (*http.Request, error) {
	u := c.baseURL + c.basePath + path
	if query != nil && len(query) > 0 {
		u += "?" + query.Encode()
	}

	var buf io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("marshal request body: %w", err)
		}
		buf = bytes.NewReader(data)
	}

	req, err := http.NewRequestWithContext(ctx, method, u, buf)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Accept", "application/vnd.api+json, application/json")
	req.Header.Set("User-Agent", userAgent)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return req, nil
}

func (c *Client) do(ctx context.Context, method, path string, query url.Values, body, out any) error {
	req, err := c.newRequest(ctx, method, path, query, body)
	if err != nil {
		return err
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("request %s %s: %w", method, path, err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read response body: %w", err)
	}

	if resp.StatusCode >= 400 {
		apiErr := &APIError{StatusCode: resp.StatusCode, Raw: string(data)}
		_ = json.Unmarshal(data, apiErr)
		if apiErr.Message == "" && apiErr.Raw == "" {
			apiErr.Raw = resp.Status
		}
		return apiErr
	}

	if out != nil && len(data) > 0 {
		if err := json.Unmarshal(data, out); err != nil {
			return fmt.Errorf("decode response body: %w", err)
		}
	}
	return nil
}
