package upstash

// Wire types for the Upstash Box API, verified against the BoxData and
// LogEntry definitions in @upstash/box (packages/sdk/src/types.ts).
// Field names are snake_case on the wire; encoding/json ignores unknown
// fields, so additive API changes will not break decoding.
//
// The SDK's deprecated use_managed_key field is intentionally omitted.

// Box statuses reported by the API.
const (
	StatusCreating = "creating"
	StatusIdle     = "idle"
	StatusRunning  = "running"
	StatusPaused   = "paused"
	StatusError    = "error"
	StatusDeleted  = "deleted"
)

// Box sizes offered by Upstash.
const (
	SizeSmall  = "small"  // 2 vCPU / 4 GB RAM / 10 GB disk
	SizeMedium = "medium" // 4 vCPU / 8 GB RAM / 20 GB disk
	SizeLarge  = "large"  // 8 vCPU / 16 GB RAM / 30 GB disk
)

// Box is one cloud sandbox as returned by GET /v2/box and GET /v2/box/{id}.
// All timestamps are Unix seconds.
type Box struct {
	ID         string   `json:"id"`
	CustomerID string   `json:"customer_id,omitempty"`
	Name       string   `json:"name,omitempty"`
	Labels     []string `json:"labels,omitempty"`
	Size       string   `json:"size,omitempty"`
	KeepAlive  bool     `json:"keep_alive,omitempty"`
	Model      string   `json:"model,omitempty"`
	Agent      string   `json:"agent,omitempty"`
	Runtime    string   `json:"runtime,omitempty"`
	Browser    bool     `json:"browser,omitempty"`
	Status     string   `json:"status"`

	NetworkPolicy *NetworkPolicy `json:"network_policy,omitempty"`
	CloneRepo     string         `json:"clone_repo,omitempty"`

	// Usage and cost counters; may be absent for young boxes.
	TotalInputTokens    int64   `json:"total_input_tokens,omitempty"`
	TotalOutputTokens   int64   `json:"total_output_tokens,omitempty"`
	TotalPrompts        int64   `json:"total_prompts,omitempty"`
	TotalCPUNs          int64   `json:"total_cpu_ns,omitempty"`
	TotalComputeCostUSD float64 `json:"total_compute_cost_usd,omitempty"`
	TotalTokenCostUSD   float64 `json:"total_token_cost_usd,omitempty"`

	SessionID string `json:"session_id,omitempty"`
	AgentID   string `json:"agent_id,omitempty"`

	LastActivityAt int64 `json:"last_activity_at,omitempty"`
	CreatedAt      int64 `json:"created_at"`
	UpdatedAt      int64 `json:"updated_at"`
}

// NetworkPolicy controls a box's egress access. When absent, the API
// defaults to allow-all.
type NetworkPolicy struct {
	Mode           string   `json:"mode"` // allow-all | deny-all | custom
	AllowedDomains []string `json:"allowed_domains,omitempty"`
	AllowedCIDRs   []string `json:"allowed_cidrs,omitempty"`
	DeniedCIDRs    []string `json:"denied_cidrs,omitempty"`
}

// Snapshot is one saved workspace image of a box.
type Snapshot struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	BoxID     string `json:"box_id"`
	SizeBytes int64  `json:"size_bytes"`
	Status    string `json:"status"` // creating | ready | error | deleted
	CreatedAt int64  `json:"created_at"`
}

// BoxRun is one agent/shell run recorded against a box.
type BoxRun struct {
	ID           string  `json:"id"`
	BoxID        string  `json:"box_id"`
	Type         string  `json:"type"` // agent | shell
	Prompt       string  `json:"prompt,omitempty"`
	Model        string  `json:"model,omitempty"`
	Status       string  `json:"status"`
	InputTokens  int64   `json:"input_tokens"`
	OutputTokens int64   `json:"output_tokens"`
	CostUSD      float64 `json:"cost_usd"`
	DurationMs   int64   `json:"duration_ms"`
	ErrorMessage string  `json:"error_message,omitempty"`
	CreatedAt    int64   `json:"created_at"`
	CompletedAt  int64   `json:"completed_at,omitempty"`
}

// LogEntry is one structured log line from GET /v2/box/{id}/logs.
type LogEntry struct {
	Timestamp int64  `json:"timestamp"` // Unix seconds
	Level     string `json:"level"`     // info | warn | error
	Source    string `json:"source"`    // system | agent | user
	Message   string `json:"message"`
}
