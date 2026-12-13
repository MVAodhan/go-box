package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"go-sbx/internal/upstash"
)

// BoxRecord is one persisted box row: cached Upstash runtime state plus
// app-owned metadata and lifecycle flags. Missing marks boxes absent from the
// most recent reconcile; Deleted marks boxes removed through the app. Both
// are retained for history and notes rather than purged.
type BoxRecord struct {
	ID             string
	Name           string
	Status         string
	Runtime        string
	Size           string
	Agent          string
	KeepAlive      bool
	APICreatedAt   int64
	APIUpdatedAt   int64
	LastActivityAt int64
	DisplayName    string
	Notes          string
	Tags           string
	Pinned         bool
	Missing        bool
	Deleted        bool
	FirstSeenAt    string
	LastSeenAt     string
}

// boxColumns lists every column in boxes, in the order Records/Record scan them.
const boxColumns = `id, name, status, runtime, size, agent, keep_alive,
	api_created_at, api_updated_at, last_activity_at,
	display_name, notes, tags, pinned, missing, deleted,
	first_seen_at, last_seen_at`

// Reconcile upserts the boxes returned by the latest Upstash poll (keyed by
// box ID, refreshing the runtime cache and clearing missing) and marks any
// other non-deleted row as missing. Rows already flagged deleted are left
// untouched. Runs in a single transaction.
func (s *Store) Reconcile(ctx context.Context, boxes []upstash.Box) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: beginning reconcile: %w", err)
	}
	defer tx.Rollback()

	now := time.Now().UTC().Format(time.RFC3339)
	seen := make([]any, 0, len(boxes))
	for _, b := range boxes {
		_, err := tx.ExecContext(ctx, `
			INSERT INTO boxes (`+boxColumns+`)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, '', '', '', 0, 0, 0, ?, ?)
			ON CONFLICT(id) DO UPDATE SET
				name = excluded.name,
				status = excluded.status,
				runtime = excluded.runtime,
				size = excluded.size,
				agent = excluded.agent,
				keep_alive = excluded.keep_alive,
				api_created_at = excluded.api_created_at,
				api_updated_at = excluded.api_updated_at,
				last_activity_at = excluded.last_activity_at,
				missing = 0,
				last_seen_at = excluded.last_seen_at`,
			b.ID, b.Name, b.Status, b.Runtime, b.Size, b.Agent, b.KeepAlive,
			b.CreatedAt, b.UpdatedAt, b.LastActivityAt, now, now,
		)
		if err != nil {
			return fmt.Errorf("store: upserting box %s: %w", b.ID, err)
		}
		seen = append(seen, b.ID)
	}

	// Mark rows absent from this poll as missing. An empty poll marks
	// everything non-deleted: the account genuinely has no boxes right now.
	missingSQL := `UPDATE boxes SET missing = 1 WHERE deleted = 0 AND missing = 0`
	args := seen
	if len(seen) > 0 {
		placeholders := strings.TrimSuffix(strings.Repeat("?,", len(seen)), ",")
		missingSQL += ` AND id NOT IN (` + placeholders + `)`
	}
	if _, err := tx.ExecContext(ctx, missingSQL, args...); err != nil {
		return fmt.Errorf("store: marking missing boxes: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("store: committing reconcile: %w", err)
	}
	return nil
}

// Records returns every persisted box row, ordered pinned-first then by ID.
// Missing and deleted rows are included; presentation filtering belongs to
// the service/UI layer.
func (s *Store) Records(ctx context.Context) ([]BoxRecord, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT `+boxColumns+` FROM boxes ORDER BY pinned DESC, id ASC`)
	if err != nil {
		return nil, fmt.Errorf("store: querying boxes: %w", err)
	}
	defer rows.Close()
	var out []BoxRecord
	for rows.Next() {
		var r BoxRecord
		if err := rows.Scan(&r.ID, &r.Name, &r.Status, &r.Runtime, &r.Size, &r.Agent,
			&r.KeepAlive, &r.APICreatedAt, &r.APIUpdatedAt, &r.LastActivityAt,
			&r.DisplayName, &r.Notes, &r.Tags, &r.Pinned, &r.Missing, &r.Deleted,
			&r.FirstSeenAt, &r.LastSeenAt); err != nil {
			return nil, fmt.Errorf("store: scanning box row: %w", err)
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: iterating box rows: %w", err)
	}
	return out, nil
}

// Record returns a single box row by Upstash box ID. It returns sql.ErrNoRows
// (unwrapped) when the box has never been seen by this app.
func (s *Store) Record(ctx context.Context, id string) (*BoxRecord, error) {
	var r BoxRecord
	err := s.db.QueryRowContext(ctx,
		`SELECT `+boxColumns+` FROM boxes WHERE id = ?`, id).Scan(
		&r.ID, &r.Name, &r.Status, &r.Runtime, &r.Size, &r.Agent,
		&r.KeepAlive, &r.APICreatedAt, &r.APIUpdatedAt, &r.LastActivityAt,
		&r.DisplayName, &r.Notes, &r.Tags, &r.Pinned, &r.Missing, &r.Deleted,
		&r.FirstSeenAt, &r.LastSeenAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
		return nil, fmt.Errorf("store: querying box %s: %w", id, err)
	}
	return &r, nil
}

// MarkDeleted flags a box as deleted through the app. Reconcile never
// touches such rows; they are kept for history/notes and stay hidden behind
// the UI's removed-box toggle.
func (s *Store) MarkDeleted(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE boxes SET deleted = 1 WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("store: marking box %s deleted: %w", id, err)
	}
	return nil
}

// SetMetadata replaces the app-owned metadata for a box. Runtime-cache fields
// are never touched here. It fails with sql.ErrNoRows (wrapped) when the box
// is not in the local database yet.
func (s *Store) SetMetadata(ctx context.Context, id, displayName, notes, tags string, pinned bool) error {
	res, err := s.db.ExecContext(ctx,
		`UPDATE boxes SET display_name = ?, notes = ?, tags = ?, pinned = ? WHERE id = ?`,
		displayName, notes, tags, pinned, id)
	if err != nil {
		return fmt.Errorf("store: updating metadata for %s: %w", id, err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("store: metadata for %s: %w", id, sql.ErrNoRows)
	}
	return nil
}
