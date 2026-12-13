import { useEffect, useState } from 'react'
import { SandboxService } from '../../bindings/go-sbx'
import type { BoxInfo, SandboxDetail, SSHInfo } from '../../bindings/go-sbx'
import { ObservabilitySection } from './ObservabilitySection'
import { SnapshotsSection } from './SnapshotsSection'
import { formatUnix, stateClass } from './ui'

function DetailBody({ info }: { info: BoxInfo }) {
  return (
    <dl className="detail-grid">
      <dt>ID</dt>
      <dd className="mono">{info.id}</dd>
      <dt>Status</dt>
      <dd>
        <span className={stateClass(info.status)}>{info.status}</span>
      </dd>
      <dt>Runtime</dt>
      <dd>{[info.runtime, info.size].filter(Boolean).join(' · ') || '—'}</dd>
      <dt>Agent</dt>
      <dd>{info.agent || '—'}</dd>
      <dt>Model</dt>
      <dd className="mono">{info.model || '—'}</dd>
      <dt>Keep alive</dt>
      <dd>{info.keepAlive ? 'yes' : 'no'}</dd>
      <dt>Labels</dt>
      <dd className="mono">{info.labels?.length ? info.labels.join(', ') : '—'}</dd>
      <dt>Clone repo</dt>
      <dd className="mono">{info.cloneRepo || '—'}</dd>
      <dt>Network policy</dt>
      <dd>{info.networkPolicyMode || '—'}</dd>
      <dt>Prompts</dt>
      <dd>{info.totalPrompts}</dd>
      <dt>Cost (compute / tokens)</dt>
      <dd>
        ${info.totalComputeCostUsd.toFixed(4)} / ${info.totalTokenCostUsd.toFixed(4)}
      </dd>
      <dt>Created</dt>
      <dd>{formatUnix(info.createdAt)}</dd>
      <dt>Last activity</dt>
      <dd>{formatUnix(info.lastActivityAt)}</dd>
    </dl>
  )
}

interface Props {
  id: string
  detail: SandboxDetail | null
  loading: boolean
  loadError: string
  sshInfo: SSHInfo | null
  sshNotice: string
  // Bumped whenever an operation completes; refetches live sections.
  refreshKey: number
  onPause: () => void
  onResume: () => void
  onRequestDelete: () => void
  onOpenTerminal: () => void
  onClose: () => void
}

export function DetailPanel(props: Props) {
  const { detail, id } = props
  const [editName, setEditName] = useState('')
  const [editTags, setEditTags] = useState('')
  const [editNotes, setEditNotes] = useState('')
  const [editPinned, setEditPinned] = useState(false)
  const [savingMeta, setSavingMeta] = useState(false)
  const [savedMsg, setSavedMsg] = useState('')
  const [metaErr, setMetaErr] = useState('')
  const [copied, setCopied] = useState(false)

  // Sync the edit form whenever a fresh detail payload arrives.
  useEffect(() => {
    if (detail) {
      setEditName(detail.view.displayName)
      setEditTags(detail.view.tags)
      setEditNotes(detail.view.notes)
      setEditPinned(detail.view.pinned)
      setSavedMsg('')
      setMetaErr('')
    }
  }, [detail])

  const saveMetadata = () => {
    setSavingMeta(true)
    setSavedMsg('')
    setMetaErr('')
    SandboxService.UpdateSandboxMetadata(id, editName, editNotes, editTags, editPinned)
      .then(() => setSavedMsg('Saved'))
      .catch((err) => setMetaErr(String(err)))
      .finally(() => setSavingMeta(false))
  }

  const copyCommand = () => {
    if (!props.sshInfo) return
    navigator.clipboard
      .writeText(props.sshInfo.command)
      .then(() => {
        setCopied(true)
        setTimeout(() => setCopied(false), 2000)
      })
      .catch(() => setMetaErr('Clipboard unavailable'))
  }

  const view = detail?.view
  const actionable = !!view && !view.missing && !view.deleted

  return (
    <section className="card detail">
      <div className="detail-head">
        <h2>{view?.displayName || view?.name || id}</h2>
        <button className="btn btn-small" onClick={props.onClose}>
          Close
        </button>
      </div>
      {actionable && (
        <div className="detail-actions">
          {view!.state === 'paused' && (
            <button className="btn btn-small" onClick={props.onResume}>
              Resume
            </button>
          )}
          {(view!.state === 'running' || view!.state === 'idle') && !view!.keepAlive && (
            <button className="btn btn-small btn-ghost" onClick={props.onPause}>
              Pause
            </button>
          )}
          {view!.keepAlive && <span className="muted">keep-alive: pause/resume disabled</span>}
          <button className="btn btn-small" onClick={props.onOpenTerminal}>
            Open terminal
          </button>
          <button className="btn btn-small btn-ghost" onClick={copyCommand}>
            Copy SSH command
          </button>
          {copied && <span className="muted">copied!</span>}
          <button className="btn btn-small btn-danger" onClick={props.onRequestDelete}>
            Delete…
          </button>
        </div>
      )}
      {props.sshInfo?.keyMissing && <p className="muted hint">{props.sshInfo.hint}</p>}
      {props.sshNotice && <p className="error">{props.sshNotice}</p>}
      {props.loading && <p className="muted">Loading details…</p>}
      {props.loadError && <p className="error">{props.loadError}</p>}
      {detail?.info && <DetailBody info={detail.info} />}
      {detail && !detail.info && detail.detailError && (
        <p className="muted">Live data unavailable: {detail.detailError}</p>
      )}
      <SnapshotsSection boxId={id} refreshKey={props.refreshKey} />
      <ObservabilitySection boxId={id} refreshKey={props.refreshKey} />
      {detail && (
        <div className="edit-form">
          <h3>Edit metadata</h3>
          <label className="field">
            Display name
            <input
              value={editName}
              onChange={(e) => setEditName(e.target.value)}
              placeholder={id}
              spellCheck={false}
            />
          </label>
          <label className="field">
            Tags <span className="muted">(comma-separated)</span>
            <input
              value={editTags}
              onChange={(e) => setEditTags(e.target.value)}
              placeholder="work, experiment"
              spellCheck={false}
            />
          </label>
          <label className="field">
            Notes
            <textarea
              rows={3}
              value={editNotes}
              onChange={(e) => setEditNotes(e.target.value)}
              placeholder="Free-form notes about this sandbox…"
            />
          </label>
          <label className="toggle">
            <input
              type="checkbox"
              checked={editPinned}
              onChange={(e) => setEditPinned(e.target.checked)}
            />
            <span className="switch" aria-hidden="true" />
            Pinned
          </label>
          {metaErr && <p className="error">{metaErr}</p>}
          <div className="modal-actions">
            {savedMsg && <span className="muted">{savedMsg}</span>}
            <button className="btn btn-small" onClick={saveMetadata} disabled={savingMeta}>
              {savingMeta ? 'Saving…' : 'Save'}
            </button>
          </div>
        </div>
      )}
    </section>
  )
}
