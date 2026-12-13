package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// Operation statuses recorded in the operations table.
const (
	OpStatusRunning = "running"
	OpStatusSuccess = "success"
	OpStatusError   = "error"
)

// defaultRecentLimit caps RecentOperations when the caller passes a
// non-positive limit.
const defaultRecentLimit = 50

// OperationRecord is one lifecycle attempt against a box, kept for the
// Activity tab and per-box history.
type OperationRecord struct {
	ID         int64
	BoxID      string
	BoxName    string
	Op         string
	Status     string
	Detail     string
	StartedAt  string
	FinishedAt string
}

// StartOperation logs the beginning of an operation and returns its ID.
// boxID may be empty for operations not tied to a specific box (e.g. prune).
func (s *Store) StartOperation(ctx context.Context, boxID, boxName, op string) (int64, error) {
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO operations (box_id, box_name, op, status, detail, started_at)
		 VALUES (?, ?, ?, ?, '', ?)`,
		boxID, boxName, op, OpStatusRunning, time.Now().UTC().Format(time.RFC3339))
	if err != nil {
		return 0, fmt.Errorf("store: starting operation %s: %w", op, err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("store: reading operation id: %w", err)
	}
	return id, nil
}

// FinishOperation closes out an operation started by StartOperation. It fails
// with sql.ErrNoRows (wrapped) when no such operation exists.
func (s *Store) FinishOperation(ctx context.Context, id int64, status, detail string) error {
	res, err := s.db.ExecContext(ctx,
		`UPDATE operations SET status = ?, detail = ?, finished_at = ? WHERE id = ?`,
		status, detail, time.Now().UTC().Format(time.RFC3339), id)
	if err != nil {
		return fmt.Errorf("store: finishing operation %d: %w", id, err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("store: finishing operation %d: %w", id, sql.ErrNoRows)
	}
	return nil
}

// RecentOperations returns the most recent operations, newest first.
func (s *Store) RecentOperations(ctx context.Context, limit int) ([]OperationRecord, error) {
	if limit <= 0 {
		limit = defaultRecentLimit
	}
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, box_id, box_name, op, status, detail, started_at, finished_at
		 FROM operations ORDER BY id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, fmt.Errorf("store: querying operations: %w", err)
	}
	defer rows.Close()
	var out []OperationRecord
	for rows.Next() {
		var r OperationRecord
		if err := rows.Scan(&r.ID, &r.BoxID, &r.BoxName, &r.Op, &r.Status,
			&r.Detail, &r.StartedAt, &r.FinishedAt); err != nil {
			return nil, fmt.Errorf("store: scanning operation row: %w", err)
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: iterating operation rows: %w", err)
	}
	return out, nil
}
