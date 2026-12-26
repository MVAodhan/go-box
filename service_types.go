package main

// DTOs shared with the frontend. Shapes here drive the generated TypeScript
// bindings (frontend/bindings/); change them deliberately and ask the user to
// run `wails3 dev` to regenerate.

// Health reports whether the Sprites connection is ready. Problem carries
// a remediation hint when Ready is false; Endpoint is shown in the footer.
type Health struct {
	Ready    bool   `json:"ready"`
	Problem  string `json:"problem"`
	Endpoint string `json:"endpoint"`
}

// SandboxView is one list row: cached Sprites runtime state. ID is the
// sprite's name within the organization (rows are keyed by it); State holds a
// Sprites status (running/warm/suspended/cold/error/deleting).
type SandboxView struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	State      string `json:"state"`
	Image      string `json:"image"`
	Size       string `json:"size"`
	URL        string `json:"url"`
	Missing    bool   `json:"missing"`
	Deleted    bool   `json:"deleted"`
	LastSeenAt string `json:"lastSeenAt"`
}

// DashboardState is the full payload the frontend renders.
type DashboardState struct {
	Health          Health        `json:"health"`
	Sandboxes       []SandboxView `json:"sandboxes"`
	LiveError       string        `json:"liveError"`
	FetchedAt       string        `json:"fetchedAt"`
	PollIntervalSec int           `json:"pollIntervalSec"`
}

// CreateRequest is the create-dialog payload from the frontend. Name is
// required — it is the sprite's identity and hostname.
type CreateRequest struct {
	Name      string  `json:"name"`
	Image     string  `json:"image"`
	CPUs      int64   `json:"cpus"`
	RAMGb     float64 `json:"ramGb"`
	DiskGb    float64 `json:"diskGb"`
	KeepAwake bool    `json:"keepAwake"`
}

// ExposePortRequest is the expose-port dialog payload. Port is required — it is the
// port inside the box the box's URL should serve. Command is optional: when
// set, Sprites runs it to start the server; when blank, the URL routes to a
// server that is already running in the box. Public, when true, also makes the
// box's URL publicly accessible without a token.
type ExposePortRequest struct {
	Port    int64  `json:"port"`
	Command string `json:"command"`
	Public  bool   `json:"public"`
}

// ExecResult is the outcome of a one-shot command run inside a box: the
// captured streams plus the exit status (0 when the command succeeded).
type ExecResult struct {
	Stdout   string `json:"stdout"`
	Stderr   string `json:"stderr"`
	ExitCode int    `json:"exitCode"`
}

// TerminalOutputEvent streams a chunk of raw PTY bytes (base64-encoded so
// split UTF-8 sequences survive JSON transport intact) to the xterm frontend.
type TerminalOutputEvent struct {
	SessionID string `json:"sessionId"`
	Data      string `json:"data"`
}

// TerminalExitEvent notifies the frontend that an interactive terminal session
// has ended.
type TerminalExitEvent struct {
	SessionID string `json:"sessionId"`
	ExitCode  int    `json:"exitCode"`
	Error     string `json:"error"`
}

// PiProviderView is one provider entry configured for Pi's models.json.
// When Name is "sprites-openrouter" and BaseURL is empty, the Sprites
// OpenRouter connector gateway URL is resolved automatically on injection.
type PiProviderView struct {
	Name    string   `json:"name"`
	BaseURL string   `json:"baseUrl"`
	API     string   `json:"api"`
	APIKey  string   `json:"apiKey"`
	Models  []string `json:"models"`
}

// PiConfigView holds the Pi provider/model overrides and default selection
// written to /home/sprite/.pi/agent/{models,settings}.json.
type PiConfigView struct {
	DefaultProvider string           `json:"defaultProvider"`
	DefaultModel    string           `json:"defaultModel"`
	Providers       []PiProviderView `json:"providers"`
}

// SSHInfo carries the SSH attach command for a sprite plus remediation state
// for the registered SSH key.
type SSHInfo struct {
	Command    string `json:"command"`
	KeyMissing bool   `json:"keyMissing"`
	Hint       string `json:"hint"`
}
