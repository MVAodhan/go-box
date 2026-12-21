import { useState } from 'react'
import type { SandboxView, SSHInfo } from '../../bindings/go-sbx'
import { stateClass } from './ui'

interface Props {
  view: SandboxView
  sshInfo: SSHInfo | null
  sshNotice: string
  servingPort: number
  onOpenTerminal: () => void
  onExposePort: () => void
  onDelete: () => void
  onClose: () => void
}

// DetailPanel is the panel for the selected sandbox: its identity and state,
// the SSH handoff (open in Terminal.app / copy the command), and the served
// app's public URL to copy into your own browser.
export function DetailPanel(props: Props) {
  const { view } = props
  const [copied, setCopied] = useState(false)

  const copy = (text: string) => {
    if (!text) return
    navigator.clipboard
      .writeText(text)
      .then(() => {
        setCopied(true)
        setTimeout(() => setCopied(false), 2000)
      })
      .catch(() => { })
  }

  return (
    <section className="card detail">
      <div className="detail-head">
        <h2>{view.name || view.id}</h2>
        <button className="btn btn-small" onClick={props.onClose}>
          Close
        </button>
      </div>
      <div className="detail-actions">
        <span className={stateClass(view.state)}>{view.state}</span>
        <button className="btn btn-small" onClick={props.onOpenTerminal}>
          Open terminal
        </button>
        <button className="btn btn-small btn-ghost" onClick={() => copy(props.sshInfo?.command ?? '')} disabled={!props.sshInfo?.command}>
          Copy SSH command
        </button>
        {view.url && (
          <button className="btn btn-small btn-ghost" onClick={() => copy(view.url)}>
            Copy URL
          </button>
        )}
        {!view.deleted && (
          <button className="btn btn-small" onClick={props.onExposePort}>
            Expose port
          </button>
        )}
        {!view.deleted && (
          <button className="btn btn-small btn-danger" onClick={props.onDelete}>
            Delete
          </button>
        )}
        {copied && <span className="muted">copied!</span>}
      </div>
      {props.sshInfo?.command && (
        <p className="muted mono hint">{props.sshInfo.command}</p>
      )}
      {view.url && (
        <p className="muted mono hint">{view.url}</p>
      )}
      {props.servingPort > 0 && (
        <p className="muted hint">Serving port {props.servingPort}</p>
      )}
      {props.sshInfo?.hint && <p className="muted hint">{props.sshInfo.hint}</p>}
      {props.sshNotice && <p className="error">{props.sshNotice}</p>}
    </section>
  )
}
