package upstash

import (
	"context"
	"net/http"
	"net/url"
)

// CreateParams describes a new box. Field names mirror the POST /v2/box wire
// format verified against the @upstash/box SDK: agent configuration is sent
// flattened as "agent" (harness) + "model", and keep_alive only when true.
type CreateParams struct {
	Name        string // optional human-readable name
	Runtime     string // node | python | golang | ruby | rust (+ -alpine variants)
	Size        string // small | medium | large (server defaults to small)
	Agent       string // optional harness: claude-code | codex | opencode | cursor | antigravity
	Model       string // required when Agent is set (e.g. anthropic/claude-sonnet-4-5)
	KeepAlive   bool   // keep compute warm; disables pause/resume
	InitCommand string // optional startup script, run on create and every resume
}

// Create provisions a new box and returns it in its initial state (typically
// "creating"). The caller tracks status transitions via Get/List polling.
func (c *Client) Create(ctx context.Context, p CreateParams) (*Box, error) {
	body := map[string]any{}
	if p.Name != "" {
		body["name"] = p.Name
	}
	if p.Runtime != "" {
		body["runtime"] = p.Runtime
	}
	if p.Size != "" {
		body["size"] = p.Size
	}
	if p.Agent != "" {
		if p.Model == "" {
			return nil, &APIError{
				Kind:    KindAPIError,
				Op:      "POST /v2/box",
				Message: "model is required when an agent harness is configured",
			}
		}
		body["agent"] = p.Agent
		body["model"] = p.Model
	}
	if p.KeepAlive {
		body["keep_alive"] = true
	}
	if p.InitCommand != "" {
		body["init_command"] = p.InitCommand
	}

	var box Box
	if err := c.do(ctx, http.MethodPost, "/v2/box", nil, body, &box); err != nil {
		return nil, err
	}
	return &box, nil
}

// Pause releases compute but preserves state. Keep-alive boxes cannot be
// paused; callers should check KeepAlive before invoking this.
func (c *Client) Pause(ctx context.Context, id string) error {
	return c.do(ctx, http.MethodPost, "/v2/box/"+url.PathEscape(id)+"/pause", nil, nil, nil)
}

// Resume wakes a paused box.
func (c *Client) Resume(ctx context.Context, id string) error {
	return c.do(ctx, http.MethodPost, "/v2/box/"+url.PathEscape(id)+"/resume", nil, nil, nil)
}

// Delete permanently removes a box. Irreversible — the UI must gate this
// behind typed-name confirmation.
func (c *Client) Delete(ctx context.Context, id string) error {
	return c.do(ctx, http.MethodDelete, "/v2/box/"+url.PathEscape(id), nil, nil, nil)
}
