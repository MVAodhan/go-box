import { useState } from 'react'
import type { SandboxView, SSHInfo } from '../../bindings/go-sbx'
import { stateClass } from './ui'
import { XIcon } from './icons'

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
    <section className="detail-panel">
      <div className="detail-head">
        <h2>{view.name || view.id}</h2>
        <div className="detail-head-actions">
          {!view.deleted && (
            <button
              className="detail-icon-btn detail-icon-danger"
              title="Delete box"
              onClick={props.onDelete}
            >
              <svg
                width="14"
                height="14"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                strokeWidth="2"
                strokeLinecap="round"
                strokeLinejoin="round"
                aria-hidden="true"
              >
                <polyline points="3 6 5 6 21 6" />
                <path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2" />
                <line x1="10" y1="11" x2="10" y2="17" />
                <line x1="14" y1="11" x2="14" y2="17" />
              </svg>
            </button>
          )}
          <button className="detail-icon-btn" title="Close" onClick={props.onClose}>
            <XIcon />
          </button>
        </div>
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
