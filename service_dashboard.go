package main

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"go-sbx/internal/store"
	"go-sbx/internal/upstash"
)

func init() {
	// Register typed events so the binding generator provides a strongly
	// typed JS/TS API for them.
	application.RegisterEvent[DashboardState]("sandboxes:changed")
	application.RegisterEvent[Operation]("operation:updated")
}

const (
	// opTimeout bounds each reconcile and on-demand API round trip.
	opTimeout = 15 * time.Second
)

// SandboxService is the Wails-bound service surface for the frontend. It
// coordinates the SQLite store (app truth) and the Upstash Box client
// (runtime truth); HTTP and SQL live in internal packages, never here.
type SandboxService struct {
	mu     sync.Mutex
	app    *application.App
	st     *store.Store
	client *upstash.Client

	snapMu sync.Mutex
	snap   DashboardState

	// pollSec is the current poll interval in seconds, adjustable at runtime
	// via SaveSettings; read lock-free by the poll loop.
	pollSec atomic.Int32
}

// NewSandboxService creates the service around the persistence layer and API
// client.
func NewSandboxService(st *store.Store, client *upstash.Client) *SandboxService {
	svc := &SandboxService{st: st, client: client}
	svc.pollSec.Store(defaultPollIntervalSec)
	return svc
}

func (s *SandboxService) bind(app *application.App) {
	s.mu.Lock()
	s.app = app
	s.mu.Unlock()
}

// start launches the background reconcile loop, honoring any persisted poll
// interval. Called once from main before app.Run; unexported so it is not
// exposed to the frontend bindings.
func (s *SandboxService) start() {
	if sec := s.loadPollInterval(); sec > 0 {
		s.pollSec.Store(int32(sec))
	}
	go s.pollLoop()
}

// pollLoop reconciles immediately, then sleeps for the current interval —
// re-read each cycle so SaveSettings takes effect without a restart.
func (s *SandboxService) pollLoop() {
	for {
		s.reconcileAndPublish()
		time.Sleep(time.Duration(s.pollSec.Load()) * time.Second)
	}
}

// Dashboard reconciles against Upstash first so Refresh is always fresh, then
// returns the latest snapshot.
func (s *SandboxService) Dashboard() (DashboardState, error) {
	s.reconcileAndPublish()
	s.snapMu.Lock()
	defer s.snapMu.Unlock()
	return s.snap, nil
}

// reconcileAndPublish pulls the box list, upserts it into the store, and
// publishes a full DashboardState snapshot (event + cache). On API failure the
// previous cache is kept and the classified error drives the health banner.
func (s *SandboxService) reconcileAndPublish() {
	ctx, cancel := context.WithTimeout(context.Background(), opTimeout)
	defer cancel()

	health := Health{Endpoint: s.client.BaseURL()}
	boxes, err := s.client.List(ctx, "")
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

// GetSandbox returns stored metadata plus a live fetch of the box. When the
// live fetch fails but the row exists locally, the cached view is still
// returned with DetailError set.
func (s *SandboxService) GetSandbox(id string) (SandboxDetail, error) {
	ctx, cancel := context.WithTimeout(context.Background(), opTimeout)
	defer cancel()

	var detail SandboxDetail
	rec, recErr := s.st.Record(ctx, id)
	if recErr == nil {
		detail.View = viewFromRecord(*rec)
	}
	box, getErr := s.client.Get(ctx, id)
	if recErr != nil && getErr != nil {
		return SandboxDetail{}, getErr
	}
	if getErr != nil {
		detail.DetailError = getErr.Error()
	} else {
		info := infoFromBox(*box)
		detail.Info = &info
	}
	return detail, nil
}

// viewFromRecord maps a persisted row onto the frontend list DTO.
func viewFromRecord(r store.BoxRecord) SandboxView {
	return SandboxView{
		ID: r.ID, Name: r.Name, Agent: r.Agent, State: r.Status,
		Runtime: r.Runtime, Size: r.Size, KeepAlive: r.KeepAlive,
		DisplayName: r.DisplayName, Notes: r.Notes, Tags: r.Tags, Pinned: r.Pinned,
		Missing: r.Missing, Deleted: r.Deleted, LastSeenAt: r.LastSeenAt,
	}
}

// infoFromBox maps a live API payload onto the frontend detail DTO.
func infoFromBox(b upstash.Box) BoxInfo {
	info := BoxInfo{
		ID: b.ID, Name: b.Name, Status: b.Status, Runtime: b.Runtime, Size: b.Size,
		Agent: b.Agent, Model: b.Model, KeepAlive: b.KeepAlive, Labels: b.Labels,
		CloneRepo: b.CloneRepo, TotalPrompts: b.TotalPrompts,
		TotalComputeCostUSD: b.TotalComputeCostUSD, TotalTokenCostUSD: b.TotalTokenCostUSD,
		CreatedAt: b.CreatedAt, UpdatedAt: b.UpdatedAt, LastActivityAt: b.LastActivityAt,
	}
	if b.NetworkPolicy != nil {
		info.NetworkPolicyMode = b.NetworkPolicy.Mode
	}
	return info
}

// remediation turns a classified client error into a user-facing hint for the
// health banner. Unknown kinds fall through to the raw (key-free) message.
func remediation(err error) string {
	switch {
	case upstash.IsKind(err, upstash.KindMissingAPIKey):
		return "Set UPSTASH_BOX_API_KEY (create a key in the Upstash Console) and relaunch the app."
	case upstash.IsKind(err, upstash.KindUnauthorized):
		return "Upstash rejected the API key. Check UPSTASH_BOX_API_KEY against the Upstash Console."
	case upstash.IsKind(err, upstash.KindRateLimited):
		return "Upstash rate limit reached; the app will keep retrying."
	case upstash.IsKind(err, upstash.KindTimeout):
		return "Could not reach the Upstash Box API. Check your network connection."
	default:
		return err.Error()
	}
}
