import { useState } from 'react'
import type { SandboxView } from '../../bindings/go-sbx'
import { formatTime, stateClass, STATES } from './ui'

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
  onClearFilters: () => void
}

export function SandboxTable(props: Props) {
  const { allCount, visible, filtered, selected, onSelect } = props
  const [copiedId, setCopiedId] = useState('')

  const copyImage = (sb: SandboxView) => {
    if (!sb.image) return
    navigator.clipboard
      .writeText(sb.image)
      .then(() => {
        setCopiedId(sb.id)
        setTimeout(() => setCopiedId(''), 1500)
      })
      .catch(() => { })
  }

  if (visible.length === 0) {
    return (
      <section className="card empty">
        <h2>{allCount === 0 ? 'No boxes yet' : 'No active boxes'}</h2>
        <p>
          {allCount === 0
            ? 'No sprites in this Fly organization yet.'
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
          placeholder="Search name…"
          spellCheck={false}
        />
        <select value={props.stateFilter} onChange={(e) => props.onStateFilterChange(e.target.value)}>
          <option value="">All states</option>
          {STATES.map((s) => (
            <option key={s} value={s}>
              {s}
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
          <colgroup>
            <col className="col-name" />
            <col className="col-state" />
            <col className="col-image" />
            <col className="col-size" />
            <col className="col-seen" />
          </colgroup>
          <thead>
            <tr>
              <th>Name</th>
              <th className="cell-state">State</th>
              <th>Image</th>
              <th>Size</th>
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
                <td className="mono cell-name" title={sb.name || sb.id}>{sb.name || sb.id}</td>
                <td className="cell-state">
                  <span className={stateClass(sb.state)}>{sb.state}</span>
                </td>
                <td className="muted">
                  <div className="image-row">
                    <span className="image-text mono" title={sb.image || 'base image'}>
                      {sb.image || 'base image'}
                    </span>
                    {sb.image && (
                      <button
                        className="icon-btn"
                        title={copiedId === sb.id ? 'Copied!' : 'Copy image reference'}
                        onClick={(e) => {
                          e.stopPropagation()
                          copyImage(sb)
                        }}
                      >
                        {copiedId === sb.id ? '✓' : 'copy'}
                      </button>
                    )}
                  </div>
                </td>
                <td className="muted cell-size">{sb.size || '—'}</td>
                <td className="muted">{formatTime(sb.lastSeenAt)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </>
  )
}
