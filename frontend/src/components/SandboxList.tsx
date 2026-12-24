import { useState } from 'react'
import type { SandboxView } from '../../bindings/go-sbx'
import { formatTime, stateClass } from './ui'

interface Props {
  allCount: number
  visible: SandboxView[]
  filtered: SandboxView[]
  selected: string
  onSelect: (id: string) => void
  onClearFilters: () => void
}

// SandboxList renders one card per sandbox in the left panel: identity and
// state on the first line, the (truncated) image reference with a copy
// affordance, and size plus last-seen underneath. Selecting a card drives the
// detail pane on the right.
export function SandboxList(props: Props) {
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
      <div className="sidebar-empty muted">
        {allCount === 0
          ? 'No boxes yet. Use “New box” to create one.'
          : 'All known boxes have been removed. Turn on “Show removed” to see them.'}
      </div>
    )
  }

  if (filtered.length === 0) {
    return (
      <div className="sidebar-empty">
        <p className="muted">No boxes match the current search and filters.</p>
        <button className="btn btn-small btn-ghost" onClick={props.onClearFilters}>
          Clear filters
        </button>
      </div>
    )
  }

  return (
    <div className="sidebar-list">
      {filtered.map((sb) => (
        <div
          key={sb.id}
          className={
            'sb-card' +
            (sb.missing || sb.deleted ? ' sb-card-missing' : '') +
            (selected === sb.id ? ' sb-card-selected' : '')
          }
          onClick={() => onSelect(sb.id)}
        >
          <div className="sb-card-head">
            <span className="sb-card-name mono" title={sb.name || sb.id}>
              {sb.name || sb.id}
            </span>
            <span className={stateClass(sb.state)}>{sb.state}</span>
          </div>
          <div className="sb-card-image muted">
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
          <div className="sb-card-meta muted">
            {sb.size || '—'} · {formatTime(sb.lastSeenAt)}
          </div>
        </div>
      ))}
    </div>
  )
}
