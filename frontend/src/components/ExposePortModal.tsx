import { useState } from 'react'
import { SandboxService } from '../../bindings/go-sbx'
import type { ExposePortRequest } from '../../bindings/go-sbx'

interface Props {
  id: string
  onClose: () => void
  onExposed: () => void
}

// ExposePortModal points the box's URL at a port inside the box. The command is
// optional: leave it blank to route to a server that is already running, or
// provide one for Sprites to run and supervise.
export function ExposePortModal({ id, onClose, onExposed }: Props) {
  const [port, setPort] = useState('')
  const [command, setCommand] = useState('')
  const [isPublic, setIsPublic] = useState(false)
  const [err, setErr] = useState('')
  const [busy, setBusy] = useState(false)

  const submit = () => {
    const portNum = Number(port)
    if (!port.trim() || !Number.isInteger(portNum) || portNum < 1 || portNum > 65535) {
      setErr('Enter a port between 1 and 65535.')
      return
    }
    const req: ExposePortRequest = {
      port: portNum,
      command: command.trim(),
      public: isPublic,
    }
    setBusy(true)
    setErr('')
    SandboxService.ExposePort(id, req)
      .then(() => {
        onExposed()
        onClose()
      })
      .catch((e) => setErr(String(e)))
      .finally(() => setBusy(false))
  }

  return (
    <div className="modal-overlay" onClick={() => !busy && onClose()}>
      <div className="modal card" onClick={(e) => e.stopPropagation()}>
        <h2>Expose a port</h2>
        <p className="muted hint">
          Point this box's URL at a port so it serves the app running there.
        </p>
        <label className="field">
          Port
          <input
            type="number"
            value={port}
            onChange={(e) => setPort(e.target.value)}
            placeholder="3000"
            autoFocus
            min={1}
            max={65535}
          />
        </label>
        <label className="field">
          Command <span className="muted">(optional)</span>
          <input
            value={command}
            onChange={(e) => setCommand(e.target.value)}
            placeholder="npm start"
            spellCheck={false}
          />
          <span className="muted hint">
            Leave blank to route to a server already running in the box.
          </span>
        </label>
        <label className="toggle">
          <input
            type="checkbox"
            checked={isPublic}
            onChange={(e) => setIsPublic(e.target.checked)}
          />
          <span className="switch" aria-hidden="true" />
          Make URL public <span className="muted">(no token required; anyone with the URL can reach it)</span>
        </label>
        {err && <p className="error">{err}</p>}
        <div className="modal-actions">
          <button className="btn btn-ghost" onClick={onClose} disabled={busy}>
            Cancel
          </button>
          <button className="btn" onClick={submit} disabled={busy}>
            {busy ? 'Exposing…' : 'Expose port'}
          </button>
        </div>
      </div>
    </div>
  )
}
