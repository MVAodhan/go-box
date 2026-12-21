package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"go-sbx/internal/sprites"
)

// BoxRecord is one persisted box row: cached Sprites runtime state plus
// lifecycle flags. Missing marks boxes absent from the most recent reconcile;
// Deleted marks boxes removed through the app. Both are retained for history
// rather than purged. ID is the sprite's name within the organization — the
// handle every Sprites endpoint takes.
type BoxRecord struct {
	ID             string
	Name           string
	Status         string
	Image          string
	CPUs           int64
	RAMGb          float64
	DiskGb         float64
	URL            string
	APICreatedAt   int64
	APIUpdatedAt   int64
	LastActivityAt int64
	Missing        bool
	Deleted        bool
	FirstSeenAt    string
	LastSeenAt     string
}

// boxColumns lists every column in boxes, in the order Records/Record scan them.
const boxColumns = `id, name, status, image, cpus, ram_gb, disk_gb, url,
	api_created_at, api_updated_at, last_activity_at,
	missing, deleted, first_seen_at, last_seen_at`

// Reconcile upserts the boxes returned by the latest Sprites poll (keyed by
// sprite name, refreshing the runtime cache and clearing missing) and marks
// any other non-deleted row as missing. Rows already flagged deleted are left
// untouched. Runs in a single transaction.
func (s *Store) Reconcile(ctx context.Context, boxes []sprites.Sprite) error {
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
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 0, 0, ?, ?)
			ON CONFLICT(id) DO UPDATE SET
				name = excluded.name,
				status = excluded.status,
				image = excluded.image,
				cpus = excluded.cpus,
				ram_gb = excluded.ram_gb,
				disk_gb = excluded.disk_gb,
				url = excluded.url,
				api_created_at = excluded.api_created_at,
				api_updated_at = excluded.api_updated_at,
				last_activity_at = excluded.last_activity_at,
				missing = 0,
				last_seen_at = excluded.last_seen_at`,
			// The sprite's name is both the row key and the name column: it is
			// the identity every Sprites endpoint (and the SSH address) takes.
			b.Name, b.Name, b.Status, b.Image, b.CPUs, b.RAMGb, b.DiskGb, b.URL,
			b.CreatedAt, b.UpdatedAt, b.LastRunningAt, now, now,
		)
		if err != nil {
			return fmt.Errorf("store: upserting box %s: %w", b.Name, err)
		}
		seen = append(seen, b.Name)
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

// Records returns every persisted box row, ordered by ID. Missing and deleted
// rows are included; presentation filtering belongs to the service/UI layer.
func (s *Store) Records(ctx context.Context) ([]BoxRecord, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT `+boxColumns+` FROM boxes ORDER BY id ASC`)
	if err != nil {
		return nil, fmt.Errorf("store: querying boxes: %w", err)
	}
	defer rows.Close()
	var out []BoxRecord
	for rows.Next() {
		var r BoxRecord
		if err := rows.Scan(&r.ID, &r.Name, &r.Status, &r.Image, &r.CPUs, &r.RAMGb,
			&r.DiskGb, &r.URL, &r.APICreatedAt, &r.APIUpdatedAt, &r.LastActivityAt,
			&r.Missing, &r.Deleted, &r.FirstSeenAt, &r.LastSeenAt); err != nil {
			return nil, fmt.Errorf("store: scanning box row: %w", err)
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: iterating box rows: %w", err)
	}
	return out, nil
}

// Record returns a single box row by sprite name. It returns sql.ErrNoRows
// (unwrapped) when the box has never been seen by this app.
func (s *Store) Record(ctx context.Context, id string) (*BoxRecord, error) {
	var r BoxRecord
	err := s.db.QueryRowContext(ctx,
		`SELECT `+boxColumns+` FROM boxes WHERE id = ?`, id).Scan(
		&r.ID, &r.Name, &r.Status, &r.Image, &r.CPUs, &r.RAMGb,
		&r.DiskGb, &r.URL, &r.APICreatedAt, &r.APIUpdatedAt, &r.LastActivityAt,
		&r.Missing, &r.Deleted, &r.FirstSeenAt, &r.LastSeenAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
		return nil, fmt.Errorf("store: querying box %s: %w", id, err)
	}
	return &r, nil
}

// MarkDeleted flags a box as deleted through the app. The row is retained for
// history; Reconcile leaves deleted rows untouched, so the flag sticks and the
// box stays visible only under the UI's "show removed" filter.
func (s *Store) MarkDeleted(ctx context.Context, id string) error {
	if _, err := s.db.ExecContext(ctx,
		`UPDATE boxes SET deleted = 1 WHERE id = ?`, id); err != nil {
		return fmt.Errorf("store: marking box %s deleted: %w", id, err)
	}
	return nil
}
