import { useEffect, useState } from 'react'
import { SandboxService } from '../../bindings/go-sbx'
import type { LogView, RunView } from '../../bindings/go-sbx'
import { formatUnix, runStatusClass } from './ui'

interface Props {
  boxId: string
  refreshKey: number
}

// ObservabilitySection shows recent structured logs and the run history for
// one box in collapsible panels. Read-only; refreshed on selection change and
// whenever an operation completes.
export function ObservabilitySection({ boxId, refreshKey }: Props) {
  const [logs, setLogs] = useState<LogView[]>([])
  const [runs, setRuns] = useState<RunView[]>([])
  const [err, setErr] = useState('')

  useEffect(() => {
    SandboxService.GetBoxLogs(boxId, 50)
      .then((list) => setLogs(list ?? []))
      .catch((e) => setErr(String(e)))
    SandboxService.GetBoxRuns(boxId)
      .then((list) => setRuns(list ?? []))
      .catch(() => { })
  }, [boxId, refreshKey])

  return (
    <>
      {err && <p className="error">{err}</p>}
      <details className="card">
        <summary>Logs ({logs.length})</summary>
        {logs.length === 0 ? (
          <p className="muted">No log entries.</p>
        ) : (
          <ul className="feed">
            {logs.map((l, i) => (
              <li key={`${l.timestamp}-${i}`}>
                <span className="muted mono">{formatUnix(l.timestamp)}</span>{' '}
                <span className="muted">
                  {l.level}/{l.source}
                </span>{' '}
                {l.message}
              </li>
            ))}
          </ul>
        )}
      </details>
      <details className="card">
        <summary>Runs ({runs.length})</summary>
        {runs.length === 0 ? (
          <p className="muted">No runs recorded.</p>
        ) : (
          <ul className="feed">
            {runs.map((r) => (
              <li key={r.id}>
                <span className={runStatusClass(r.status)}>{r.status}</span>{' '}
                <span className="muted">{r.type}</span>{' '}
                {r.model && <span className="mono muted">{r.model}</span>}{' '}
                <span className="muted">
                  · ${r.costUsd.toFixed(4)} · {(r.durationMs / 1000).toFixed(1)}s ·{' '}
                  {formatUnix(r.createdAt)}
                </span>
                {r.prompt && <div className="feed-detail muted">{r.prompt.slice(0, 120)}</div>}
                {r.errorMessage && <div className="feed-detail error">{r.errorMessage}</div>}
              </li>
            ))}
          </ul>
        )}
      </details>
    </>
  )
}
