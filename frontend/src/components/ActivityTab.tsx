import type { Operation } from '../../bindings/go-sbx'
import { formatTime, opStatusClass } from './ui'

interface Props {
  ops: Operation[]
  opNames: string[]
  opFilter: string
  onOpFilterChange: (v: string) => void
}

export function ActivityTab({ ops, opNames, opFilter, onOpFilterChange }: Props) {
  return (
    <>
      <div className="toolbar">
        <select value={opFilter} onChange={(e) => onOpFilterChange(e.target.value)}>
          <option value="">All boxes</option>
          {opNames.map((n) => (
            <option key={n} value={n}>
              {n}
            </option>
          ))}
        </select>
      </div>
      <section className="card feed">
        {ops.length === 0 ? (
          <p className="muted">No operations yet.</p>
        ) : (
          <ul>
            {ops.map((op) => (
              <li key={op.id}>
                <span className={opStatusClass(op.status)}>{op.status}</span>{' '}
                <strong>{op.op}</strong> <span className="mono">{op.sandboxName}</span>{' '}
                <span className="muted">· {formatTime(op.finishedAt || op.startedAt)}</span>
                {op.detail && <div className="feed-detail muted">{op.detail}</div>}
              </li>
            ))}
          </ul>
        )}
      </section>
    </>
  )
}
