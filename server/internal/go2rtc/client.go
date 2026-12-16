// Package go2rtc is a tiny client for go2rtc's HTTP API.
package go2rtc

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Client struct {
	base string
	hc   *http.Client
}

func New(base string) *Client {
	return &Client{base: strings.TrimRight(base, "/"), hc: &http.Client{}}
}

func (c *Client) do(ctx context.Context, method, path string, q url.Values, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, method, c.base+path+"?"+q.Encode(), nil)
	if err != nil {
		return err
	}
	resp, err := c.hc.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("go2rtc %s %s: %s: %s", method, path, resp.Status, strings.TrimSpace(string(body)))
	}
	return nil
}

// Put registers (or replaces) a stream.
func (c *Client) Put(ctx context.Context, name, src string) error {
	return c.do(ctx, http.MethodPut, "/api/streams", url.Values{"name": {name}, "src": {src}}, 10*time.Second)
}

// Delete removes a stream.
func (c *Client) Delete(ctx context.Context, name string) error {
	return c.do(ctx, http.MethodDelete, "/api/streams", url.Values{"src": {name}}, 10*time.Second)
}

// Probe connects the stream's producer and blocks until it works or fails.
func (c *Client) Probe(ctx context.Context, name string) error {
	return c.do(ctx, http.MethodGet, "/api/streams", url.Values{"src": {name}, "video": {"all"}, "audio": {"all"}}, 30*time.Second)
}

// Ping reports whether the go2rtc API answers.
func (c *Client) Ping(ctx context.Context) error {
	return c.do(ctx, http.MethodGet, "/api/streams", url.Values{}, 3*time.Second)
}

// List returns the names of all streams go2rtc currently has.
func (c *Client) List(ctx context.Context) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"/api/streams", nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return nil, fmt.Errorf("go2rtc GET /api/streams: %s", resp.Status)
	}
	var m map[string]json.RawMessage
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&m); err != nil {
		return nil, err
	}
	names := make([]string, 0, len(m))
	for n := range m {
		names = append(names, n)
	}
	return names, nil
}
