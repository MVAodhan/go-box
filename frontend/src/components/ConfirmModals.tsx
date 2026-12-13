import { useState } from 'react'

interface DeleteConfirmProps {
  label: string
  boxId: string
  onCancel: () => void
  onConfirm: () => void
}

// DeleteConfirmModal requires explicitly entering the box's ID before a
// destructive delete can proceed. The Copy ID button copies exactly that
// string, so users verify which sandbox they are about to remove while still
// confirming deliberately.
export function DeleteConfirmModal({ label, boxId, onCancel, onConfirm }: DeleteConfirmProps) {
  const [input, setInput] = useState('')
  const [copied, setCopied] = useState(false)

  const copyId = () => {
    navigator.clipboard
      .writeText(boxId)
      .then(() => {
        setCopied(true)
        setTimeout(() => setCopied(false), 2000)
      })
      .catch(() => { })
  }

  return (
    <div className="modal-overlay">
      <div className="modal card">
        <h2>Delete box</h2>
        <p>
          This permanently deletes <strong className="mono">{label}</strong> and its state. This
          cannot be undone.
        </p>
        <div className="row">
          <code className="mono">{boxId}</code>
          <button className="btn btn-small btn-ghost" type="button" onClick={copyId}>
            Copy ID
          </button>
          {copied && <span className="muted">copied!</span>}
        </div>
        <label className="field">
          Type the box ID to confirm
          <input
            value={input}
            onChange={(e) => setInput(e.target.value)}
            placeholder={boxId}
            autoFocus
            spellCheck={false}
          />
        </label>
        <div className="modal-actions">
          <button className="btn btn-ghost" onClick={onCancel}>
            Cancel
          </button>
          <button className="btn btn-danger" disabled={input !== boxId} onClick={onConfirm}>
            Delete
          </button>
        </div>
      </div>
    </div>
  )
}
