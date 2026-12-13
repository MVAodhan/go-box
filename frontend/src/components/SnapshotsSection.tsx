import { useEffect, useState } from 'react'
import { SandboxService } from '../../bindings/go-sbx'
import type { SnapshotView } from '../../bindings/go-sbx'
import { formatUnix } from './ui'

interface Props {
  boxId: string
  refreshKey: number
}

// SnapshotsSection lists the snapshots belonging to one box and offers
// take/delete. Delete uses a two-click confirm (no typed ID needed: snapshots
// are recreatable workspace images, not live compute).
export function SnapshotsSection({ boxId, refreshKey }: Props) {
  const [snapshots, setSnapshots] = useState<SnapshotView[]>([])
  const [name, setName] = useState('')
  const [taking, setTaking] = useState(false)
  const [confirmID, setConfirmID] = useState('')
  const [err, setErr] = useState('')

  const load = () => {
    SandboxService.ListSnapshots()
      .then((list) => setSnapshots((list ?? []).filter((s) => s.boxID === boxId)))
      .catch((e) => setErr(String(e)))
  }

  useEffect(() => {
    load()
    setTaking(false)
    // Refetch whenever the selection changes or an operation completes.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [boxId, refreshKey])

  const take = () => {
    setErr('')
    setTaking(true)
    SandboxService.TakeSnapshot(boxId, name.trim())
      .then(() => setName(''))
      .catch((e) => {
        setErr(String(e))
        setTaking(false)
      })
  }

  const remove = (id: string) => {
    if (confirmID !== id) {
      setConfirmID(id)
      return
    }
    setErr('')
    SandboxService.DeleteSnapshot(boxId, id)
      .then(load)
      .catch((e) => setErr(String(e)))
      .finally(() => setConfirmID(''))
  }

  return (
    <div className="edit-form">
      <h3>Snapshots</h3>
      {snapshots.length === 0 && <p className="muted">No snapshots yet for this box.</p>}
      <ul className="feed">
        {snapshots.map((s) => (
          <li key={s.id}>
            <strong>{s.name || s.id}</strong>{' '}
            <span className="muted">
              · {s.status} · {(s.sizeBytes / 1e6).toFixed(1)} MB · {formatUnix(s.createdAt)}
            </span>{' '}
            <button className="btn btn-small btn-danger" onClick={() => remove(s.id)}>
              {confirmID === s.id ? 'Confirm?' : 'Delete'}
            </button>
          </li>
        ))}
      </ul>
      <div className="row">
        <input
          value={name}
          onChange={(e) => setName(e.target.value)}
          placeholder="snapshot name (optional)"
          spellCheck={false}
        />
        <button className="btn btn-small" onClick={take} disabled={taking}>
          {taking ? 'Snapshotting…' : 'Take snapshot'}
        </button>
      </div>
      {err && <p className="error">{err}</p>}
    </div>
  )
}
