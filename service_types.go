package main

// DTOs shared with the frontend. Shapes here drive the generated TypeScript
// bindings (frontend/bindings/); change them deliberately and ask the user to
// run `wails3 dev` to regenerate.

// Health reports whether the Upstash Box connection is ready. Problem carries
// a remediation hint when Ready is false; Endpoint is shown in the footer.
type Health struct {
	Ready    bool   `json:"ready"`
	Problem  string `json:"problem"`
	Endpoint string `json:"endpoint"`
}

// SandboxView is one merged list row: cached Upstash runtime state plus
// app-side metadata. ID is the stable Upstash box ID (rows are keyed by it);
// State holds an Upstash status (creating/idle/running/paused/error/deleted).
type SandboxView struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Agent       string `json:"agent"`
	State       string `json:"state"`
	Runtime     string `json:"runtime"`
	Size        string `json:"size"`
	KeepAlive   bool   `json:"keepAlive"`
	DisplayName string `json:"displayName"`
	Notes       string `json:"notes"`
	Tags        string `json:"tags"`
	Pinned      bool   `json:"pinned"`
	Missing     bool   `json:"missing"`
	Deleted     bool   `json:"deleted"`
	LastSeenAt  string `json:"lastSeenAt"`
}

// DashboardState is the full payload the frontend renders.
type DashboardState struct {
	Health          Health        `json:"health"`
	Sandboxes       []SandboxView `json:"sandboxes"`
	LiveError       string        `json:"liveError"`
	FetchedAt       string        `json:"fetchedAt"`
	PollIntervalSec int           `json:"pollIntervalSec"`
}

// BoxInfo is the detail payload for one box: Upstash runtime fields with
// Unix-second timestamps.
type BoxInfo struct {
	ID                  string   `json:"id"`
	Name                string   `json:"name"`
	Status              string   `json:"status"`
	Runtime             string   `json:"runtime"`
	Size                string   `json:"size"`
	Agent               string   `json:"agent"`
	Model               string   `json:"model"`
	KeepAlive           bool     `json:"keepAlive"`
	Labels              []string `json:"labels"`
	CloneRepo           string   `json:"cloneRepo"`
	NetworkPolicyMode   string   `json:"networkPolicyMode"`
	TotalPrompts        int64    `json:"totalPrompts"`
	TotalComputeCostUSD float64  `json:"totalComputeCostUsd"`
	TotalTokenCostUSD   float64  `json:"totalTokenCostUsd"`
	CreatedAt           int64    `json:"createdAt"`
	UpdatedAt           int64    `json:"updatedAt"`
	LastActivityAt      int64    `json:"lastActivityAt"`
}

// SandboxDetail pairs stored metadata with a live box fetch.
type SandboxDetail struct {
	View        SandboxView `json:"view"`
	Info        *BoxInfo    `json:"info"`
	DetailError string      `json:"detailError"`
}

// Operation is one lifecycle attempt against a sandbox.
type Operation struct {
	ID          int64  `json:"id"`
	SandboxName string `json:"sandboxName"`
	Op          string `json:"op"`
	Status      string `json:"status"`
	Detail      string `json:"detail"`
	StartedAt   string `json:"startedAt"`
	FinishedAt  string `json:"finishedAt"`
}

// CreateRequest is the create-dialog payload from the frontend. Agent and
// Model are optional; when Agent is set, Model is required (Upstash Box wire
// format flattens agent config into "agent" + "model"). When SnapshotID is
// set, the box is provisioned from that golden-image snapshot instead and the
// runtime/size/agent fields are ignored.
type CreateRequest struct {
	Name       string `json:"name"`
	Runtime    string `json:"runtime"`
	Size       string `json:"size"`
	Agent      string `json:"agent"`
	Model      string `json:"model"`
	KeepAlive  bool   `json:"keepAlive"`
	SnapshotID string `json:"snapshotId"`
}

// SnapshotView is one saved snapshot row shown in the UI.
type SnapshotView struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	BoxID     string `json:"boxID"`
	BoxName   string `json:"boxName"`
	SizeBytes int64  `json:"sizeBytes"`
	Status    string `json:"status"`
	CreatedAt int64  `json:"createdAt"`
}

// RunView is one recorded agent/shell run for the detail panel.
type RunView struct {
	ID           string  `json:"id"`
	Type         string  `json:"type"`
	Status       string  `json:"status"`
	Prompt       string  `json:"prompt"`
	Model        string  `json:"model"`
	InputTokens  int64   `json:"inputTokens"`
	OutputTokens int64   `json:"outputTokens"`
	CostUSD      float64 `json:"costUsd"`
	DurationMs   int64   `json:"durationMs"`
	ErrorMessage string  `json:"errorMessage"`
	CreatedAt    int64   `json:"createdAt"`
	CompletedAt  int64   `json:"completedAt"`
}

// LogView is one structured log line for the detail panel.
type LogView struct {
	Timestamp int64  `json:"timestamp"`
	Level     string `json:"level"`
	Source    string `json:"source"`
	Message   string `json:"message"`
}

// SSHInfo carries the SSH attach command for a box plus remediation state
// for the registered private key.
type SSHInfo struct {
	Command    string `json:"command"`
	KeyMissing bool   `json:"keyMissing"`
	Hint       string `json:"hint"`
}

// AppSettings is the user-configurable app behavior payload, used for both
// reading (Settings) and saving (SaveSettings). Secrets such as
// UPSTASH_BOX_API_KEY are never part of settings or SQLite.
type AppSettings struct {
	PollIntervalSec int    `json:"pollIntervalSec"`
	DefaultRuntime  string `json:"defaultRuntime"`
	DefaultSize     string `json:"defaultSize"`
}
