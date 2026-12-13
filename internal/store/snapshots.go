package store

import (
	"context"
	"fmt"
)

// SnapshotRecord is one row of the local snapshot registry. Rows outlive
// their source box so snapshots stay visible after deletion; BoxName is
// resolved from the boxes cache (display name → name → box id) at read time.
type SnapshotRecord struct {
	ID        string
	BoxID     string
	BoxName   string
	Name      string
	SizeBytes int64
	Status    string
	CreatedAt int64
}

// UpsertSnapshots inserts or refreshes registry rows in a single transaction.
func (s *Store) UpsertSnapshots(ctx context.Context, recs []SnapshotRecord) error {
	if len(recs) == 0 {
		return nil
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: beginning snapshot upsert: %w", err)
	}
	defer tx.Rollback()
	for _, r := range recs {
		_, err := tx.ExecContext(ctx, `
			INSERT INTO snapshots (id, box_id, name, size_bytes, status, created_at)
			VALUES (?, ?, ?, ?, ?, ?)
			ON CONFLICT(id) DO UPDATE SET
				box_id = excluded.box_id,
				name = excluded.name,
				size_bytes = excluded.size_bytes,
				status = excluded.status,
				created_at = excluded.created_at`,
			r.ID, r.BoxID, r.Name, r.SizeBytes, r.Status, r.CreatedAt)
		if err != nil {
			return fmt.Errorf("store: upserting snapshot %s: %w", r.ID, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("store: committing snapshot upsert: %w", err)
	}
	return nil
}

// SnapshotRecords returns the registry newest-first, joining the boxes cache
// for human-readable source names.
func (s *Store) SnapshotRecords(ctx context.Context) ([]SnapshotRecord, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT s.id, s.box_id,
		       COALESCE(NULLIF(b.display_name, ''), NULLIF(b.name, ''), s.box_id) AS box_name,
		       s.name, s.size_bytes, s.status, s.created_at
		FROM snapshots s
		LEFT JOIN boxes b ON b.id = s.box_id
		ORDER BY s.created_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("store: querying snapshots: %w", err)
	}
	defer rows.Close()
	var out []SnapshotRecord
	for rows.Next() {
		var r SnapshotRecord
		if err := rows.Scan(&r.ID, &r.BoxID, &r.BoxName, &r.Name, &r.SizeBytes, &r.Status, &r.CreatedAt); err != nil {
			return nil, fmt.Errorf("store: scanning snapshot row: %w", err)
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: iterating snapshot rows: %w", err)
	}
	return out, nil
}

// DeleteSnapshotRecord removes one registry row (called after a successful
// API-side snapshot delete).
func (s *Store) DeleteSnapshotRecord(ctx context.Context, id string) error {
	if _, err := s.db.ExecContext(ctx, `DELETE FROM snapshots WHERE id = ?`, id); err != nil {
		return fmt.Errorf("store: deleting snapshot record %s: %w", id, err)
	}
	return nil
}
