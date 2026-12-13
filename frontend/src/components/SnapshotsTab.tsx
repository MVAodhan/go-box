import { useState } from 'react'
import { SandboxService } from '../../bindings/go-sbx'
import type { SnapshotView } from '../../bindings/go-sbx'
import { formatUnix, snapshotStatusClass } from './ui'

interface Props {
  snapshots: SnapshotView[]
  onCreateFrom: (snapshotId: string) => void
  // Called after a local mutation so the owner can refresh the registry.
  onMutated: () => void
}

// SnapshotsTab renders the locally-registered snapshot list with a detail
// card and actions (create box from snapshot, delete). Data arrives from the
// owner (instant registry read + snapshots:changed events); this component
// never fetches on its own.
export function SnapshotsTab({ snapshots, onCreateFrom, onMutated }: Props) {
  const [selected, setSelected] = useState('')
  const [sourceFilter, setSourceFilter] = useState('')
  const [confirmID, setConfirmID] = useState('')
  const [err, setErr] = useState('')

  const sources = [...new Set(snapshots.map((s) => s.boxName))].sort()
  const filtered = sourceFilter ? snapshots.filter((s) => s.boxName === sourceFilter) : snapshots
  const sel = snapshots.find((s) => s.id === selected) ?? null

  const remove = () => {
    if (!sel) return
    setErr('')
    SandboxService.DeleteSnapshot(sel.boxID, sel.id)
      .then(() => {
        setSelected('')
        setConfirmID('')
        onMutated()
      })
      .catch((e) => setErr(String(e)))
  }

  if (snapshots.length === 0) {
    return (
      <section className="card empty">
        <h2>No snapshots yet</h2>
        <p>
          Open a box and use <strong>Take snapshot</strong> in its detail panel to capture a
          golden image you can spawn new boxes from.
        </p>
        {err && <p className="error">{err}</p>}
      </section>
    )
  }

  return (
    <>
      <div className="toolbar">
        <select value={sourceFilter} onChange={(e) => setSourceFilter(e.target.value)}>
          <option value="">All source boxes</option>
          {sources.map((n) => (
            <option key={n} value={n}>
              {n}
            </option>
          ))}
        </select>
      </div>

      <table className="sandbox-table">
        <thead>
          <tr>
            <th>Name</th>
            <th>Source box</th>
            <th>Status</th>
            <th>Size</th>
            <th>Created</th>
          </tr>
        </thead>
        <tbody>
          {filtered.map((s) => (
            <tr
              key={s.id}
              className={selected === s.id ? 'row-selected' : ''}
              onClick={() => setSelected(s.id)}
            >
              <td>{s.name || s.id}</td>
              <td className="muted">{s.boxName}</td>
              <td>
                <span className={snapshotStatusClass(s.status)}>{s.status}</span>
              </td>
              <td className="muted">{(s.sizeBytes / 1e6).toFixed(1)} MB</td>
              <td className="muted">{formatUnix(s.createdAt)}</td>
            </tr>
          ))}
        </tbody>
      </table>

      {err && <p className="error">{err}</p>}

      {sel && (
        <section className="card detail">
          <div className="detail-head">
            <h2>{sel.name || sel.id}</h2>
            <button className="btn btn-small" onClick={() => setSelected('')}>
              Close
            </button>
          </div>
          <div className="detail-actions">
            <button className="btn btn-small" onClick={() => onCreateFrom(sel.id)}>
              Create box…
            </button>
            <button
              className="btn btn-small btn-danger"
              onClick={() => (confirmID === sel.id ? remove() : setConfirmID(sel.id))}
            >
              {confirmID === sel.id ? 'Confirm?' : 'Delete'}
            </button>
          </div>
          <dl className="detail-grid">
            <dt>ID</dt>
            <dd className="mono">{sel.id}</dd>
            <dt>Source box</dt>
            <dd>{sel.boxName}</dd>
            <dt>Status</dt>
            <dd>
              <span className={snapshotStatusClass(sel.status)}>{sel.status}</span>
            </dd>
            <dt>Size</dt>
            <dd>{(sel.sizeBytes / 1e6).toFixed(1)} MB</dd>
            <dt>Created</dt>
            <dd>{formatUnix(sel.createdAt)}</dd>
          </dl>
        </section>
      )}
    </>
  )
}
