import { useEffect, useState } from 'react'
import { SandboxService } from '../../bindings/go-sbx'
import type { CreateRequest, SnapshotView } from '../../bindings/go-sbx'
import { MODEL_SUGGESTIONS, RUNTIMES, SIZES } from './ui'

// '' means no agent harness; the rest mirror Upstash Box built-in harnesses.
const AGENTS = ['', 'claude-code', 'codex', 'opencode', 'cursor', 'antigravity']

type SourceMode = 'fresh' | 'snapshot'

function suggestName(agent: string): string {
  return `${agent || 'box'}-${Date.now().toString(36)}`
}

interface Props {
  defaultRuntime?: string
  defaultSize?: string
  // Pre-select a snapshot (and open in snapshot mode) when launched from the
  // Snapshots tab's "Create box…" action.
  initialSnapshotId?: string
  initialMode?: SourceMode
  onClose: () => void
  onSubmitted: () => void
}

export function CreateModal({
  defaultRuntime,
  defaultSize,
  initialSnapshotId,
  initialMode,
  onClose,
  onSubmitted,
}: Props) {
  const [mode, setMode] = useState<SourceMode>(initialMode ?? 'fresh')
  const [name, setName] = useState(suggestName(''))
  const [runtime, setRuntime] = useState(defaultRuntime || 'node')
  const [size, setSize] = useState(defaultSize || 'small')
  const [agent, setAgent] = useState('')
  const [model, setModel] = useState('')
  const [keepAlive, setKeepAlive] = useState(false)
  const [snapshots, setSnapshots] = useState<SnapshotView[]>([])
  const [snapshotId, setSnapshotId] = useState(initialSnapshotId ?? '')
  const [err, setErr] = useState('')
  const [busy, setBusy] = useState(false)

  // Snapshots are only needed (and only fetched) in snapshot mode; refresh
  // first so the picker shows anything created outside this modal.
  useEffect(() => {
    if (mode !== 'snapshot') return
    SandboxService.RefreshSnapshots()
      .then((list) => setSnapshots(list ?? []))
      .catch((e) => setErr(String(e)))
  }, [mode])

  const submit = () => {
    const req: CreateRequest = {
      name: name.trim(),
      runtime,
      size,
      agent,
      model: model.trim(),
      keepAlive,
      snapshotId: mode === 'snapshot' ? snapshotId : '',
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

  const needsModel = mode === 'fresh' && agent !== '' && model.trim() === ''
  const needsSnapshot = mode === 'snapshot' && snapshotId === ''

  return (
    <div className="modal-overlay" onClick={() => !busy && onClose()}>
      <div className="modal card" onClick={(e) => e.stopPropagation()}>
        <h2>New box</h2>
        <label className="field">
          Source
          <select value={mode} onChange={(e) => setMode(e.target.value as SourceMode)}>
            <option value="fresh">Fresh box</option>
            <option value="snapshot">From snapshot</option>
          </select>
        </label>
        <label className="field">
          Name <span className="muted">(optional)</span>
          <input
            value={name}
            onChange={(e) => setName(e.target.value)}
            placeholder="my-box"
            autoFocus
            spellCheck={false}
          />
        </label>
        {mode === 'snapshot' ? (
          <label className="field">
            Snapshot
            <select value={snapshotId} onChange={(e) => setSnapshotId(e.target.value)}>
              <option value="">Select a snapshot…</option>
              {snapshots.map((s) => (
                <option key={s.id} value={s.id}>
                  {s.name || s.id} · {s.boxName} · {s.status}
                </option>
              ))}
            </select>
          </label>
        ) : (
          <>
            <div className="row">
              <label className="field">
                Runtime
                <select value={runtime} onChange={(e) => setRuntime(e.target.value)}>
                  {RUNTIMES.map((r) => (
                    <option key={r} value={r}>
                      {r}
                    </option>
                  ))}
                </select>
              </label>
              <label className="field">
                Size
                <select value={size} onChange={(e) => setSize(e.target.value)}>
                  {SIZES.map((s) => (
                    <option key={s} value={s}>
                      {s}
                    </option>
                  ))}
                </select>
              </label>
            </div>
            <label className="field">
              Agent harness <span className="muted">(optional)</span>
              <select value={agent} onChange={(e) => setAgent(e.target.value)}>
                {AGENTS.map((a) => (
                  <option key={a} value={a}>
                    {a || 'none'}
                  </option>
                ))}
              </select>
            </label>
            {agent !== '' && (
              <label className="field">
                Model <span className="muted">(required with a harness)</span>
                <input
                  value={model}
                  onChange={(e) => setModel(e.target.value)}
                  list="model-suggestions"
                  placeholder="anthropic/claude-sonnet-4-5"
                  spellCheck={false}
                />
                <datalist id="model-suggestions">
                  {(MODEL_SUGGESTIONS[agent] ?? []).map((m) => (
                    <option key={m} value={m} />
                  ))}
                </datalist>
                <span className="muted hint">
                  Format: provider/model — e.g. openrouter/&lt;vendor&gt;/&lt;model&gt; for
                  OpenRouter. Agent runs use the provider API key saved in your Upstash Console;
                  keys are never entered in this app. The chosen model drives API/console agent
                  runs; an interactive CLI inside the box keeps its own default unless an init
                  command sets it.
                </span>
              </label>
            )}
          </>
        )}
        <label className="toggle">
          <input
            type="checkbox"
            checked={keepAlive}
            onChange={(e) => setKeepAlive(e.target.checked)}
          />
          <span className="switch" aria-hidden="true" />
          Keep alive <span className="muted">(no idle auto-pause; disables pause/resume)</span>
        </label>
        {err && <p className="error">{err}</p>}
        <p className="muted hint">
          Boxes are billed while running; idle boxes auto-pause unless keep-alive is set.
        </p>
        <div className="modal-actions">
          <button className="btn btn-ghost" onClick={onClose} disabled={busy}>
            Cancel
          </button>
          <button className="btn" onClick={submit} disabled={busy || needsModel || needsSnapshot}>
            {busy ? 'Creating…' : 'Create'}
          </button>
        </div>
      </div>
    </div>
  )
}
