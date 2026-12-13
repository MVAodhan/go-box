package upstash

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

// pollInterval is how often the bounded readiness polls re-check state.
const pollInterval = 2 * time.Second

// CreateSnapshot starts an asynchronous snapshot of a box and returns its
// initial record (status "creating"). Use WaitSnapshotReady to block until it
// reaches a terminal state, mirroring the SDK's behaviour.
func (c *Client) CreateSnapshot(ctx context.Context, boxID, name string) (*Snapshot, error) {
	var snap Snapshot
	path := "/v2/box/" + url.PathEscape(boxID) + "/snapshots"
	if err := c.do(ctx, http.MethodPost, path, nil, map[string]any{"name": name}, &snap); err != nil {
		return nil, err
	}
	return &snap, nil
}

// ListSnapshots returns the snapshots belonging to one box.
func (c *Client) ListSnapshots(ctx context.Context, boxID string) ([]Snapshot, error) {
	var resp struct {
		Snapshots []Snapshot `json:"snapshots"`
	}
	path := "/v2/box/" + url.PathEscape(boxID) + "/snapshots"
	if err := c.do(ctx, http.MethodGet, path, nil, nil, &resp); err != nil {
		return nil, err
	}
	return resp.Snapshots, nil
}

// DeleteSnapshot removes one snapshot permanently.
func (c *Client) DeleteSnapshot(ctx context.Context, boxID, snapshotID string) error {
	path := "/v2/box/" + url.PathEscape(boxID) + "/snapshots/" + url.PathEscape(snapshotID)
	return c.do(ctx, http.MethodDelete, path, nil, nil, nil)
}

// FromSnapshotParams describes creating a box from an existing snapshot. The
// image carries runtime/size/agent configuration; only identity fields are
// sent here.
type FromSnapshotParams struct {
	SnapshotID string
	Name       string
	KeepAlive  bool
}

// CreateFromSnapshot provisions a new box from a snapshot. The returned box
// is typically still "creating"; use WaitBoxReady to block until usable.
func (c *Client) CreateFromSnapshot(ctx context.Context, p FromSnapshotParams) (*Box, error) {
	body := map[string]any{"snapshot_id": p.SnapshotID}
	if p.Name != "" {
		body["name"] = p.Name
	}
	if p.KeepAlive {
		body["keep_alive"] = true
	}
	var box Box
	if err := c.do(ctx, http.MethodPost, "/v2/box/from-snapshot", nil, body, &box); err != nil {
		return nil, err
	}
	return &box, nil
}

// WaitSnapshotReady polls until the snapshot leaves "creating" or the context
// deadline expires. A returned snapshot with Status "error" means the snapshot
// itself failed; callers should treat that as a failure.
func (c *Client) WaitSnapshotReady(ctx context.Context, boxID, snapshotID string) (*Snapshot, error) {
	for {
		snapshots, err := c.ListSnapshots(ctx, boxID)
		if err != nil {
			return nil, err
		}
		for _, s := range snapshots {
			if s.ID == snapshotID && s.Status != StatusCreating {
				return &s, nil
			}
		}
		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("snapshot %s did not become ready: %w", snapshotID, ctx.Err())
		case <-time.After(pollInterval):
		}
	}
}

// WaitBoxReady polls until the box leaves "creating" or the context deadline
// expires, mirroring the SDK's bounded provisioning poll.
func (c *Client) WaitBoxReady(ctx context.Context, id string) (*Box, error) {
	for {
		box, err := c.Get(ctx, id)
		if err != nil {
			return nil, err
		}
		if box.Status != StatusCreating {
			return box, nil
		}
		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("box %s did not finish provisioning: %w", id, ctx.Err())
		case <-time.After(pollInterval):
		}
	}
}
