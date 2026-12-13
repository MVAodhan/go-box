import type { SandboxView } from '../../bindings/go-sbx'
import { formatTime, stateClass } from './ui'

interface Props {
  allCount: number
  visible: SandboxView[]
  filtered: SandboxView[]
  selected: string
  onSelect: (id: string) => void
  query: string
  onQueryChange: (v: string) => void
  stateFilter: string
  onStateFilterChange: (v: string) => void
  agentFilter: string
  onAgentFilterChange: (v: string) => void
  distinctAgents: string[]
  runtimeFilter: string
  onRuntimeFilterChange: (v: string) => void
  distinctRuntimes: string[]
  onClearFilters: () => void
}

export function SandboxTable(props: Props) {
  const { allCount, visible, filtered, selected, onSelect } = props

  if (visible.length === 0) {
    return (
      <section className="card empty">
        <h2>{allCount === 0 ? 'No boxes yet' : 'No active boxes'}</h2>
        <p>
          {allCount === 0
            ? 'No boxes in this Upstash account yet.'
            : 'All known boxes have been removed. Use the Show removed switch above to see them.'}
        </p>
      </section>
    )
  }

  return (
    <>
      <div className="toolbar">
        <input
          className="search"
          value={props.query}
          onChange={(e) => props.onQueryChange(e.target.value)}
          placeholder="Search name, notes, tags…"
          spellCheck={false}
        />
        <select value={props.stateFilter} onChange={(e) => props.onStateFilterChange(e.target.value)}>
          <option value="">All states</option>
          <option value="creating">creating</option>
          <option value="idle">idle</option>
          <option value="running">running</option>
          <option value="paused">paused</option>
          <option value="error">error</option>
        </select>
        <select value={props.agentFilter} onChange={(e) => props.onAgentFilterChange(e.target.value)}>
          <option value="">All agents</option>
          {props.distinctAgents.map((a) => (
            <option key={a} value={a}>
              {a}
            </option>
          ))}
        </select>
        <select value={props.runtimeFilter} onChange={(e) => props.onRuntimeFilterChange(e.target.value)}>
          <option value="">All runtimes</option>
          {props.distinctRuntimes.map((r) => (
            <option key={r} value={r}>
              {r}
            </option>
          ))}
        </select>
      </div>

      {filtered.length === 0 ? (
        <section className="card empty">
          <h2>No matches</h2>
          <p>No boxes match the current search and filters.</p>
          <button className="btn btn-small" onClick={props.onClearFilters}>
            Clear filters
          </button>
        </section>
      ) : (
        <table className="sandbox-table">
          <thead>
            <tr>
              <th>Name</th>
              <th>Agent</th>
              <th>State</th>
              <th>Runtime</th>
              <th>Last seen</th>
            </tr>
          </thead>
          <tbody>
            {filtered.map((sb) => (
              <tr
                key={sb.id}
                className={
                  sb.missing || sb.deleted
                    ? 'row-missing'
                    : selected === sb.id
                      ? 'row-selected'
                      : ''
                }
                onClick={() => onSelect(sb.id)}
              >
                <td>
                  {sb.pinned && <span title="pinned">📌 </span>}
                  {sb.displayName || sb.name || sb.id}
                  {sb.displayName && (
                    <span className="muted mono"> · {sb.name || sb.id}</span>
                  )}
                </td>
                <td>{sb.agent}</td>
                <td>
                  <span className={stateClass(sb.state)}>{sb.state}</span>
                </td>
                <td className="muted">
                  {[sb.runtime, sb.size].filter(Boolean).join(' · ') || '—'}
                </td>
                <td className="muted">{formatTime(sb.lastSeenAt)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </>
  )
}
