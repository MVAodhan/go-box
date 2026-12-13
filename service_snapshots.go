package main

import (
	"context"
	"fmt"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"go-sbx/internal/store"
	"go-sbx/internal/upstash"
)

func init() {
	// Pushed whenever the snapshot registry changes so open tabs repaint.
	application.RegisterEvent[[]SnapshotView]("snapshots:changed")
}

// snapshotWaitTimeout bounds snapshot creation and from-snapshot provisioning,
// mirroring the SDK's five-minute polling cap plus slack.
const snapshotWaitTimeout = 6 * time.Minute

// opSnapshot is the operation name recorded for snapshot creation.
const opSnapshot = "snapshot"

// ListSnapshots returns the local snapshot registry instantly — no API calls.
// The registry is kept warm by RefreshSnapshots and by completed operations,
// and survives source-box deletion.
func (s *SandboxService) ListSnapshots() ([]SnapshotView, error) {
	ctx, cancel := context.WithTimeout(context.Background(), opTimeout)
	defer cancel()
	recs, err := s.st.SnapshotRecords(ctx)
	if err != nil {
		return nil, err
	}
	views := make([]SnapshotView, 0, len(recs))
	for _, r := range recs {
		views = append(views, SnapshotView{
			ID: r.ID, Name: r.Name, BoxID: r.BoxID, BoxName: r.BoxName,
			SizeBytes: r.SizeBytes, Status: r.Status, CreatedAt: r.CreatedAt,
		})
	}
	return views, nil
}

// RefreshSnapshots aggregates snapshots from the API across live boxes plus
// locally retained ones, merges them into the registry, publishes the change
// event, and returns the fresh list. Boxes whose snapshot list fails are
// skipped rather than fatal; an empty aggregate never purges the registry.
func (s *SandboxService) RefreshSnapshots() ([]SnapshotView, error) {
	ctx, cancel := context.WithTimeout(context.Background(), opTimeout)
	defer cancel()

	type boxRef struct{ id, name string }
	var refs []boxRef
	seen := map[string]bool{}
	addRef := func(id, name string) {
		if id == "" || seen[id] {
			return
		}
		seen[id] = true
		refs = append(refs, boxRef{id: id, name: name})
	}

	if boxes, err := s.client.List(ctx, ""); err == nil {
		for _, b := range boxes {
			name := b.Name
			if name == "" {
				name = b.ID
			}
			addRef(b.ID, name)
		}
	}
	// Local store rows survive box deletion; include them so snapshots of
	// deleted boxes remain discoverable.
	if records, err := s.st.Records(ctx); err == nil {
		for _, r := range records {
			name := r.DisplayName
			if name == "" {
				name = r.Name
			}
			if name == "" {
				name = r.ID
			}
			addRef(r.ID, name)
		}
	}

	var recs []store.SnapshotRecord
	for _, ref := range refs {
		snaps, serr := s.client.ListSnapshots(ctx, ref.id)
		if serr != nil {
			continue
		}
		for _, sn := range snaps {
			recs = append(recs, store.SnapshotRecord{
				ID: sn.ID, BoxID: ref.id, Name: sn.Name,
				SizeBytes: sn.SizeBytes, Status: sn.Status, CreatedAt: sn.CreatedAt,
			})
		}
	}
	if err := s.st.UpsertSnapshots(ctx, recs); err != nil {
		return nil, err
	}
	s.emitSnapshots()
	return s.ListSnapshots()
}

// TakeSnapshot starts an async snapshot operation for a box. An empty name
// gets an auto-generated one. Completion arrives via operation:updated once
// the snapshot reaches a terminal state; the registry gains the row as soon
// as it is ready.
func (s *SandboxService) TakeSnapshot(id, name string) (Operation, error) {
	if name == "" {
		name = fmt.Sprintf("go-sbx-%d", time.Now().Unix())
	}
	label, _, err := s.boxLabelAndGuard(id)
	if err != nil {
		return Operation{}, err
	}
	opID, op, err := s.beginOperation(id, label, opSnapshot)
	if err != nil {
		return Operation{}, err
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), snapshotWaitTimeout)
		defer cancel()
		snap, err := s.client.CreateSnapshot(ctx, id, name)
		if err == nil {
			snap, err = s.client.WaitSnapshotReady(ctx, id, snap.ID)
			if err == nil && snap.Status == upstash.StatusError {
				err = fmt.Errorf("snapshot %s failed", snap.ID)
			}
		}
		detail := ""
		if err == nil {
			detail = fmt.Sprintf("snapshot %s ready (%d bytes)", snap.ID, snap.SizeBytes)
			_ = s.st.UpsertSnapshots(ctx, []store.SnapshotRecord{{
				ID: snap.ID, BoxID: id, Name: snap.Name,
				SizeBytes: snap.SizeBytes, Status: snap.Status, CreatedAt: snap.CreatedAt,
			}})
			s.emitSnapshots()
		}
		s.finishOperation(opID, op, detail, err, false)
	}()
	return op, nil
}

// DeleteSnapshot removes one snapshot permanently (synchronous; fast call).
func (s *SandboxService) DeleteSnapshot(boxID, snapshotID string) error {
	ctx, cancel := context.WithTimeout(context.Background(), opTimeout)
	defer cancel()
	if err := s.client.DeleteSnapshot(ctx, boxID, snapshotID); err != nil {
		return err
	}
	if err := s.st.DeleteSnapshotRecord(ctx, snapshotID); err != nil {
		return err
	}
	s.emitSnapshots()
	return nil
}

// createFromSnapshot provisions a box from a golden-image snapshot and waits
// until it is usable before completing the operation.
func (s *SandboxService) createFromSnapshot(req CreateRequest) (Operation, error) {
	opID, op, err := s.beginOperation("", req.Name, opCreate)
	if err != nil {
		return Operation{}, err
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), snapshotWaitTimeout)
		defer cancel()
		box, err := s.client.CreateFromSnapshot(ctx, upstash.FromSnapshotParams{
			SnapshotID: req.SnapshotID,
			Name:       req.Name,
			KeepAlive:  req.KeepAlive,
		})
		if err == nil {
			box, err = s.client.WaitBoxReady(ctx, box.ID)
			if err == nil && box.Status == upstash.StatusError {
				err = fmt.Errorf("box provisioning failed")
			}
		}
		detail := ""
		if err == nil {
			detail = fmt.Sprintf("box %s created from snapshot %s (%s)", box.ID, req.SnapshotID, box.Status)
		}
		s.finishOperation(opID, op, detail, err, true)
	}()
	return op, nil
}

// emitSnapshots pushes the current registry to the frontend.
func (s *SandboxService) emitSnapshots() {
	views, err := s.ListSnapshots()
	if err != nil {
		return
	}
	s.mu.Lock()
	app := s.app
	s.mu.Unlock()
	if app != nil {
		app.Event.Emit("snapshots:changed", views)
	}
}
