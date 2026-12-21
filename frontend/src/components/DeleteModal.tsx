import { useState } from 'react'
import { SandboxService } from '../../bindings/go-sbx'
import type { SandboxView } from '../../bindings/go-sbx'

interface Props {
  view: SandboxView
  onClose: () => void
  onDeleted: () => void
}

// DeleteModal is the confirmation dialog for destroying a sandbox. Deletion is
// irreversible, so the user must type the box's exact ID — the sprite's name,
// which the Copy ID button copies verbatim — before the Delete button enables.
export function DeleteModal({ view, onClose, onDeleted }: Props) {
  const [typed, setTyped] = useState('')
  const [copied, setCopied] = useState(false)
  const [err, setErr] = useState('')
  const [busy, setBusy] = useState(false)

  const confirmed = typed === view.id

  const copyId = () => {
    navigator.clipboard
      .writeText(view.id)
      .then(() => {
        setCopied(true)
        setTimeout(() => setCopied(false), 2000)
      })
      .catch(() => { })
  }

  const submit = () => {
    if (!confirmed || busy) return
    setBusy(true)
    setErr('')
    SandboxService.DeleteSandbox(view.id)
      .then(() => {
        onDeleted()
        onClose()
      })
      .catch((e) => setErr(String(e)))
      .finally(() => setBusy(false))
  }

  return (
    <div className="modal-overlay" onClick={() => !busy && onClose()}>
      <div className="modal card" onClick={(e) => e.stopPropagation()}>
        <h2>Delete {view.name || view.id}</h2>
        <p className="error">
          This permanently destroys the sandbox and its filesystem. This cannot be undone.
        </p>
        <div className="field">
          Box ID
          <div className="id-row">
            <span className="mono">{view.id}</span>
            <button className="icon-btn" onClick={copyId} disabled={busy} title="Copy the box ID">
              {copied ? '✓' : 'Copy ID'}
            </button>
          </div>
        </div>
        <label className="field">
          Type the ID exactly to confirm
          <input
            value={typed}
            onChange={(e) => setTyped(e.target.value)}
            placeholder={view.id}
            autoFocus
            spellCheck={false}
            disabled={busy}
          />
        </label>
        {err && <p className="error">{err}</p>}
        <div className="modal-actions">
          <button className="btn btn-ghost" onClick={onClose} disabled={busy}>
            Cancel
          </button>
          <button className="btn btn-danger" onClick={submit} disabled={busy || !confirmed}>
            {busy ? 'Deleting…' : 'Delete box'}
          </button>
        </div>
      </div>
    </div>
  )
}
