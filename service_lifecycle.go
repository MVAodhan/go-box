package main

import (
	"context"
	"fmt"
	"time"

	"go-sbx/internal/store"
	"go-sbx/internal/upstash"
)

// Operation names recorded in the operations table.
const (
	opCreate = "create"
	opPause  = "pause"
	opResume = "resume"
	opDelete = "delete"
)

// Lifecycle operations are asynchronous: each method logs a running
// operation, kicks off the API call in a goroutine, and returns immediately.
// Completion arrives via operation:updated events plus a refreshed dashboard
// snapshot once the goroutine finishes.

// CreateSandbox starts an async create operation for the requested box —
// fresh or from a golden-image snapshot, decided by req.SnapshotID.
func (s *SandboxService) CreateSandbox(req CreateRequest) (Operation, error) {
	if req.SnapshotID != "" {
		return s.createFromSnapshot(req)
	}
	if req.Agent != "" && req.Model == "" {
		return Operation{}, fmt.Errorf("model is required when an agent harness is selected")
	}
	opID, op, err := s.beginOperation("", req.Name, opCreate)
	if err != nil {
		return Operation{}, err
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), opTimeout)
		defer cancel()
		box, err := s.client.Create(ctx, upstash.CreateParams{
			Name:      req.Name,
			Runtime:   req.Runtime,
			Size:      req.Size,
			Agent:     req.Agent,
			Model:     req.Model,
			KeepAlive: req.KeepAlive,
		})
		detail := ""
		if err == nil {
			detail = "box " + box.ID + " created (" + box.Status + ")"
			if req.Agent != "" || req.Model != "" {
				detail += fmt.Sprintf(" [harness=%s model=%s]", req.Agent, req.Model)
			}
		}
		s.finishOperation(opID, op, detail, err, true)
	}()
	return op, nil
}

// PauseSandbox starts an async pause operation. Keep-alive boxes cannot be
// paused (Upstash Box constraint).
func (s *SandboxService) PauseSandbox(id string) (Operation, error) {
	name, keepAlive, err := s.boxLabelAndGuard(id)
	if err != nil {
		return Operation{}, err
	}
	if keepAlive {
		return Operation{}, fmt.Errorf("keep-alive boxes cannot be paused")
	}
	return s.startSimpleOperation(id, name, opPause, func(ctx context.Context) (string, error) {
		return "", s.client.Pause(ctx, id)
	})
}

// ResumeSandbox starts an async resume operation for a paused box.
func (s *SandboxService) ResumeSandbox(id string) (Operation, error) {
	name, _, err := s.boxLabelAndGuard(id)
	if err != nil {
		return Operation{}, err
	}
	return s.startSimpleOperation(id, name, opResume, func(ctx context.Context) (string, error) {
		return "", s.client.Resume(ctx, id)
	})
}

// DeleteSandbox starts an async delete operation. The UI must gate this
// behind typed-name confirmation; on success the local row is flagged
// deleted so it is kept for history rather than marked missing.
func (s *SandboxService) DeleteSandbox(id string) (Operation, error) {
	name, _, err := s.boxLabelAndGuard(id)
	if err != nil {
		return Operation{}, err
	}
	return s.startSimpleOperation(id, name, opDelete, func(ctx context.Context) (string, error) {
		if err := s.client.Delete(ctx, id); err != nil {
			return "", err
		}
		if merr := s.st.MarkDeleted(ctx, id); merr != nil {
			return "", merr
		}
		return "box " + id + " deleted", nil
	})
}

// startSimpleOperation runs one client call as a logged async operation.
func (s *SandboxService) startSimpleOperation(
	boxID, boxName, op string,
	call func(ctx context.Context) (string, error),
) (Operation, error) {
	opID, started, err := s.beginOperation(boxID, boxName, op)
	if err != nil {
		return Operation{}, err
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), opTimeout)
		defer cancel()
		detail, err := call(ctx)
		s.finishOperation(opID, started, detail, err, true)
	}()
	return started, nil
}

// boxLabelAndGuard resolves the display label for a box and reports whether
// it is keep-alive. A missing local record is not fatal — the API call will
// surface any real problem.
func (s *SandboxService) boxLabelAndGuard(id string) (string, bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), opTimeout)
	defer cancel()
	rec, err := s.st.Record(ctx, id)
	if err != nil {
		return id, false, nil
	}
	label := rec.DisplayName
	if label == "" {
		label = rec.Name
	}
	if label == "" {
		label = id
	}
	return label, rec.KeepAlive, nil
}

// beginOperation logs a running operation and emits it so the UI can show
// progress immediately.
func (s *SandboxService) beginOperation(boxID, boxName, op string) (int64, Operation, error) {
	ctx, cancel := context.WithTimeout(context.Background(), opTimeout)
	defer cancel()
	id, err := s.st.StartOperation(ctx, boxID, boxName, op)
	if err != nil {
		return 0, Operation{}, err
	}
	o := Operation{
		ID: id, SandboxName: boxName, Op: op,
		Status:    store.OpStatusRunning,
		StartedAt: time.Now().UTC().Format(time.RFC3339),
	}
	s.emitOperation(o)
	return id, o, nil
}

// finishOperation closes out an operation and emits the update. When
// refreshDashboard is set, the dashboard is republished too so mutations are
// visible without waiting for the next poll.
func (s *SandboxService) finishOperation(opID int64, base Operation, detail string, err error, refreshDashboard bool) {
	ctx, cancel := context.WithTimeout(context.Background(), opTimeout)
	defer cancel()
	status := store.OpStatusSuccess
	if err != nil {
		status = store.OpStatusError
		if detail == "" {
			detail = err.Error()
		}
	}
	_ = s.st.FinishOperation(ctx, opID, status, detail)

	finished := base
	finished.Status = status
	finished.Detail = detail
	finished.FinishedAt = time.Now().UTC().Format(time.RFC3339)
	s.emitOperation(finished)
	if refreshDashboard {
		s.reconcileAndPublish()
	}
}

// emitOperation pushes an operation update to the frontend.
func (s *SandboxService) emitOperation(op Operation) {
	s.mu.Lock()
	app := s.app
	s.mu.Unlock()
	if app != nil {
		app.Event.Emit("operation:updated", op)
	}
}
