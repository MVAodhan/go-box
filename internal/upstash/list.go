package upstash

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// List returns all boxes visible to the API key. When label is non-empty,
// only boxes carrying that label are returned (GET /v2/box?label=...).
func (c *Client) List(ctx context.Context, label string) ([]Box, error) {
	var query url.Values
	if label != "" {
		query = url.Values{"label": {label}}
	}
	var boxes []Box
	if err := c.do(ctx, http.MethodGet, "/v2/box", query, nil, &boxes); err != nil {
		return nil, err
	}
	return boxes, nil
}

// Get fetches a single box by ID (GET /v2/box/{id}).
func (c *Client) Get(ctx context.Context, id string) (*Box, error) {
	var box Box
	path := "/v2/box/" + url.PathEscape(id)
	if err := c.do(ctx, http.MethodGet, path, nil, nil, &box); err != nil {
		return nil, err
	}
	return &box, nil
}

// GetStatus fetches only the status string for a box
// (GET /v2/box/{id}/status). The result is one of the Status* constants.
func (c *Client) GetStatus(ctx context.Context, id string) (string, error) {
	var resp struct {
		Status string `json:"status"`
	}
	path := "/v2/box/" + url.PathEscape(id) + "/status"
	if err := c.do(ctx, http.MethodGet, path, nil, nil, &resp); err != nil {
		return "", err
	}
	return resp.Status, nil
}

// ListBoxRuns returns the run history for a box, newest first
// (GET /v2/box/{id}/runs).
func (c *Client) ListBoxRuns(ctx context.Context, id string) ([]BoxRun, error) {
	var resp struct {
		Runs []BoxRun `json:"runs"`
	}
	path := "/v2/box/" + url.PathEscape(id) + "/runs"
	if err := c.do(ctx, http.MethodGet, path, nil, nil, &resp); err != nil {
		return nil, err
	}
	return resp.Runs, nil
}

// Logs returns log entries for a box (GET /v2/box/{id}/logs). Zero values
// for offset and limit omit the corresponding query parameters, letting the
// API apply its defaults.
func (c *Client) Logs(ctx context.Context, id string, offset, limit int) ([]LogEntry, error) {
	// url.Values is a map type: initialize before Set or writes panic.
	query := url.Values{}
	if offset > 0 {
		query.Set("offset", strconv.Itoa(offset))
	}
	if limit > 0 {
		query.Set("limit", strconv.Itoa(limit))
	}
	var resp struct {
		Logs []LogEntry `json:"logs"`
	}
	path := "/v2/box/" + url.PathEscape(id) + "/logs"
	if err := c.do(ctx, http.MethodGet, path, query, nil, &resp); err != nil {
		return nil, err
	}
	return resp.Logs, nil
}
