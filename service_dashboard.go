package main

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"go-sbx/internal/sprites"
	"go-sbx/internal/store"
)

func init() {
	// Register typed events so the binding generator provides a strongly
	// typed JS/TS API for them.
	application.RegisterEvent[DashboardState]("sandboxes:changed")
	application.RegisterEvent[TerminalOutputEvent]("terminal:output")
	application.RegisterEvent[TerminalExitEvent]("terminal:exit")
}

const (
	// opTimeout bounds each reconcile and on-demand API round trip.
	opTimeout = 15 * time.Second
	// defaultPollIntervalSec is how often the dashboard re-polls Sprites.
	defaultPollIntervalSec = 5
)

// SandboxService is the Wails-bound service surface for the frontend. It
// coordinates the SQLite store (app truth) and the Sprites client
// (runtime truth); HTTP and SQL live in internal packages, never here.
type SandboxService struct {
	mu     sync.Mutex
	app    *application.App
	st     *store.Store
	client *sprites.Client

	snapMu sync.Mutex
	snap   DashboardState

	// pollSec is the current poll interval in seconds, read lock-free by the
	// poll loop.
	pollSec atomic.Int32

	termMu    sync.Mutex
	terminals map[string]*sprites.TerminalSession
}

// NewSandboxService creates the service around the persistence layer and API
// client.
func NewSandboxService(st *store.Store, client *sprites.Client) *SandboxService {
	svc := &SandboxService{
		st:        st,
		client:    client,
		terminals: make(map[string]*sprites.TerminalSession),
	}
	svc.pollSec.Store(defaultPollIntervalSec)
	return svc
}

func (s *SandboxService) bind(app *application.App) {
	s.mu.Lock()
	s.app = app
	s.mu.Unlock()
}

// start launches the background reconcile loop. Called once from main before
// app.Run; unexported so it is not exposed to the frontend bindings.
func (s *SandboxService) start() {
	go s.pollLoop()
}

// pollLoop reconciles immediately, then sleeps for the poll interval.
func (s *SandboxService) pollLoop() {
	for {
		s.reconcileAndPublish()
		time.Sleep(time.Duration(s.pollSec.Load()) * time.Second)
	}
}

// Dashboard reconciles against Sprites first so Refresh is always fresh, then
// returns the latest snapshot.
func (s *SandboxService) Dashboard() (DashboardState, error) {
	s.reconcileAndPublish()
	s.snapMu.Lock()
	defer s.snapMu.Unlock()
	return s.snap, nil
}

// reconcileAndPublish pulls the sprite list, upserts it into the store, and
// publishes a full DashboardState snapshot (event + cache). On API failure the
// previous cache is kept and the classified error drives the health banner.
func (s *SandboxService) reconcileAndPublish() {
	ctx, cancel := context.WithTimeout(context.Background(), opTimeout)
	defer cancel()

	health := Health{Endpoint: s.client.BaseURL()}
	boxes, err := s.client.List(ctx)
	if err != nil {
		health.Problem = remediation(err)
	} else {
		health.Ready = true
		if rerr := s.st.Reconcile(ctx, boxes); rerr != nil {
			health.Problem = "local database error: " + rerr.Error()
		}
	}

	state := DashboardState{
		Health:          health,
		FetchedAt:       time.Now().UTC().Format(time.RFC3339),
		PollIntervalSec: int(s.pollSec.Load()),
	}
	if err != nil {
		state.LiveError = err.Error()
	}
	if records, rerr := s.st.Records(ctx); rerr == nil {
		state.Sandboxes = make([]SandboxView, 0, len(records))
		for _, r := range records {
			state.Sandboxes = append(state.Sandboxes, viewFromRecord(r))
		}
	}
	s.publish(state)
}

// publish caches the snapshot and pushes it to the frontend.
func (s *SandboxService) publish(state DashboardState) {
	s.snapMu.Lock()
	s.snap = state
	s.snapMu.Unlock()

	s.mu.Lock()
	app := s.app
	s.mu.Unlock()
	if app != nil {
		app.Event.Emit("sandboxes:changed", state)
	}
}

// viewFromRecord maps a persisted row onto the frontend list DTO.
func viewFromRecord(r store.BoxRecord) SandboxView {
	return SandboxView{
		ID: r.ID, Name: r.Name, State: r.Status,
		Image: r.Image, Size: sizeLabel(r.CPUs, r.RAMGb, r.DiskGb),
		URL:     r.URL,
		Missing: r.Missing, Deleted: r.Deleted, LastSeenAt: r.LastSeenAt,
	}
}

// sizeLabel renders the cached resource config as a compact table label.
func sizeLabel(cpus int64, ramGb, diskGb float64) string {
	if cpus == 0 && ramGb == 0 && diskGb == 0 {
		return ""
	}
	parts := make([]string, 0, 3)
	if cpus > 0 {
		parts = append(parts, fmt.Sprintf("%d vCPU", cpus))
	}
	if ramGb > 0 {
		parts = append(parts, fmt.Sprintf("%g GB", ramGb))
	}
	if diskGb > 0 {
		parts = append(parts, fmt.Sprintf("%g GB disk", diskGb))
	}
	return strings.Join(parts, " · ")
}

// remediation turns a classified client error into a user-facing hint for the
// health banner. Unknown kinds fall through to the raw (key-free) message.
func remediation(err error) string {
	switch {
	case sprites.IsKind(err, sprites.KindMissingToken):
		return "Set SPRITES_TOKEN (create an organization token at fly.io/dashboard/<org>/sprites/tokens) and relaunch the app."
	case sprites.IsKind(err, sprites.KindUnauthorized):
		return "Fly rejected the Sprites token. Check SPRITES_TOKEN against the Fly.io dashboard."
	case sprites.IsKind(err, sprites.KindRateLimited):
		return "Fly rate limit reached; the app will keep retrying."
	case sprites.IsKind(err, sprites.KindTimeout):
		return "Could not reach the Sprites API. Check your network connection."
	default:
		return err.Error()
	}
}
