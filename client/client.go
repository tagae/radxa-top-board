// Package client talks to the service over its control socket.
package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"time"

	"radxa-penta-sata/api"
)

// Client sends requests to the service.
type Client struct {
	http http.Client
}

// New returns a client for the service listening on socketPath.
func New(socketPath string) *Client {
	dial := func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "unix", socketPath)
	}
	return &Client{http.Client{
		Timeout:   10 * time.Second,
		Transport: &http.Transport{DialContext: dial},
	}}
}

// Status asks the service what it is doing.
func (c *Client) Status() (api.Status, error) {
	var status api.Status
	err := c.do(http.MethodGet, api.StatusPath, nil, &status)
	return status, err
}

// SetFan changes the fan mode, and returns what the fan does as a result.
func (c *Client) SetFan(req api.FanRequest) (api.Fan, error) {
	var result api.Fan
	err := c.do(http.MethodPut, api.FanPath, req, &result)
	return result, err
}

// SetDisplay turns the display on or off.
func (c *Client) SetDisplay(enabled bool) error {
	return c.do(http.MethodPut, api.DisplayPath, api.DisplayRequest{Enabled: &enabled}, nil)
}

// do sends body, if not nil, and decodes the response into result, if not nil.
func (c *Client) do(method, path string, body, result any) error {
	var payload io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return err
		}
		payload = bytes.NewReader(data)
	}
	// The host is irrelevant, as the transport always dials the socket.
	req, err := http.NewRequest(method, "http://localhost"+path, payload)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.http.Do(req)
	if err != nil {
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			err = urlErr.Err
		}
		return fmt.Errorf("connect to service: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var refusal api.Error
		if json.NewDecoder(resp.Body).Decode(&refusal) != nil || refusal.Error == "" {
			return fmt.Errorf("service: %s", resp.Status)
		}
		return errors.New(refusal.Error)
	}
	if result == nil {
		return nil
	}
	return json.NewDecoder(resp.Body).Decode(result)
}
