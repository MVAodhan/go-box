import { useState } from 'react'
import { SandboxService } from '../../bindings/go-sbx'
import type { CreateRequest } from '../../bindings/go-sbx'
import { CPU_OPTIONS, DISK_OPTIONS, RAM_OPTIONS } from './ui'

function suggestName(): string {
  return `box-${Date.now().toString(36)}`
}

interface Props {
  onClose: () => void
  onSubmitted: () => void
}

export function CreateModal({ onClose, onSubmitted }: Props) {
  const [name, setName] = useState(suggestName())
  const [image, setImage] = useState('')
  const [cpus, setCPUs] = useState(8)
  const [ramGb, setRAMGb] = useState(4)
  const [diskGb, setDiskGb] = useState(100)
  const [keepAwake, setKeepAwake] = useState(false)
  const [err, setErr] = useState('')
  const [busy, setBusy] = useState(false)

  const submit = () => {
    const req: CreateRequest = {
      name: name.trim(),
      image: image.trim(),
      cpus,
      ramGb,
      diskGb,
      keepAwake,
    }
    setBusy(true)
    setErr('')
    SandboxService.CreateSandbox(req)
      .then(() => {
        onSubmitted()
        onClose()
      })
      .catch((e) => setErr(String(e)))
      .finally(() => setBusy(false))
  }

  return (
    <div className="modal-overlay" onClick={() => !busy && onClose()}>
      <div className="modal card" onClick={(e) => e.stopPropagation()}>
        <h2>New box</h2>
        <label className="field">
          Name
          <input
            value={name}
            onChange={(e) => setName(e.target.value)}
            placeholder="my-box"
            autoFocus
            spellCheck={false}
          />
          <span className="muted hint">
            The sprite's identity and hostname: starts with a letter or digit, then letters,
            digits, _ . -, at most 64 characters, no --.
          </span>
        </label>
        <label className="field">
          Image <span className="muted">(optional)</span>
          <input
            value={image}
            onChange={(e) => setImage(e.target.value)}
            placeholder="ghcr.io/acme/image:tag (empty = Sprites base image)"
            spellCheck={false}
          />
          <span className="muted hint">
            Any public or private OCI image with an explicit tag or digest, for
            linux/amd64. Fixed at creation.
          </span>
        </label>
        <div className="row">
          <label className="field">
            vCPUs
            <select value={cpus} onChange={(e) => setCPUs(Number(e.target.value))}>
              {CPU_OPTIONS.map((c) => (
                <option key={c} value={c}>
                  {c}
                </option>
              ))}
            </select>
          </label>
          <label className="field">
            RAM (GiB)
            <select value={ramGb} onChange={(e) => setRAMGb(Number(e.target.value))}>
              {RAM_OPTIONS.map((r) => (
                <option key={r} value={r}>
                  {r}
                </option>
              ))}
            </select>
          </label>
          <label className="field">
            Disk (GiB)
            <select value={diskGb} onChange={(e) => setDiskGb(Number(e.target.value))}>
              {DISK_OPTIONS.map((d) => (
                <option key={d} value={d}>
                  {d}
                </option>
              ))}
            </select>
          </label>
        </div>
        <label className="toggle">
          <input
            type="checkbox"
            checked={keepAwake}
            onChange={(e) => setKeepAwake(e.target.checked)}
          />
          <span className="switch" aria-hidden="true" />
          Keep awake <span className="muted">(never sleeps on idle; billed while running)</span>
        </label>
        {err && <p className="error">{err}</p>}
        <p className="muted hint">
          Sprites sleep when idle by default and wake on the next request. Boxes are billed
          while running.
        </p>
        <div className="modal-actions">
          <button className="btn btn-ghost" onClick={onClose} disabled={busy}>
            Cancel
          </button>
          <button className="btn" onClick={submit} disabled={busy}>
            {busy ? 'Creating…' : 'Create'}
          </button>
        </div>
      </div>
    </div>
  )
}
