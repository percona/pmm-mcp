// Package pmm is a thin read-only HTTP client for the PMM REST API.
package pmm

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/percona/pmm-mcp/internal/config"
)

type Client struct {
	baseURL string
	token   string
	http    *http.Client
	cfg     *config.Config
}

// New builds a PMM client with a bearer token and optional TLS verification.
func New(cfg *config.Config) *Client {
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: !cfg.VerifyTLS},
	}
	return &Client{
		baseURL: strings.TrimRight(cfg.URL, "/"),
		token:   cfg.APIToken,
		http: &http.Client{
			Timeout:   time.Duration(cfg.TimeoutSeconds) * time.Second,
			Transport: tr,
		},
		cfg: cfg,
	}
}

func (c *Client) do(ctx context.Context, method, path string, query url.Values, body any) (json.RawMessage, error) {
	u := c.baseURL + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}

	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reader = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, method, u, reader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("PMM API %s %s returned %d: %s", method, path, resp.StatusCode, string(data))
	}
	return json.RawMessage(data), nil
}

// Get performs a GET request, dropping empty query params.
func (c *Client) Get(ctx context.Context, path string, query url.Values) (json.RawMessage, error) {
	return c.do(ctx, http.MethodGet, path, query, nil)
}

// Post performs a POST request with a JSON body.
func (c *Client) Post(ctx context.Context, path string, body any) (json.RawMessage, error) {
	return c.do(ctx, http.MethodPost, path, nil, body)
}

// DefaultPeriod returns (from, to) ISO8601 timestamps based on the configured
// default time range, mirroring the Python _default_period helper.
func (c *Client) DefaultPeriod() (string, string) {
	now := time.Now().UTC()
	hours := map[string]int{"1h": 1, "3h": 3, "6h": 6, "12h": 12, "24h": 24}
	h, ok := hours[c.cfg.DefaultTimeRange]
	if !ok {
		h = 1
	}
	start := now.Add(-time.Duration(h) * time.Hour)
	const f = "2006-01-02T15:04:05Z"
	return start.Format(f), now.Format(f)
}
