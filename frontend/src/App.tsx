import { useEffect, useState } from 'react'
import { Events } from '@wailsio/runtime'
import { SandboxService } from '../bindings/go-sbx'
import type { DashboardState, SandboxView, SSHInfo } from '../bindings/go-sbx'
import { SandboxesChanged } from '../bindings/events'
import { CreateModal } from './components/CreateModal'
import { DeleteModal } from './components/DeleteModal'
import { DetailPanel } from './components/DetailPanel'
import { ExposePortModal } from './components/ExposePortModal'
import { SandboxTable } from './components/SandboxTable'
import { SettingsModal } from './components/SettingsModal'
import { formatTime } from './components/ui'

function App() {
  const [state, setState] = useState<DashboardState | null>(null)
  const [loadError, setLoadError] = useState('')
  const [selected, setSelected] = useState('')
  const [sshInfo, setSshInfo] = useState<SSHInfo | null>(null)
  const [sshNotice, setSshNotice] = useState('')

  const [showRemoved, setShowRemoved] = useState(false)
  const [query, setQuery] = useState('')
  const [stateFilter, setStateFilter] = useState('')

  const [showCreate, setShowCreate] = useState(false)
  const [showSettings, setShowSettings] = useState(false)
  const [deleteTarget, setDeleteTarget] = useState<SandboxView | null>(null)
  const [showExposePort, setShowExposePort] = useState(false)
  const [servingPort, setServingPort] = useState(0)

  const load = () => {
    SandboxService.Dashboard()
      .then((s) => {
        setState(s)
        setLoadError('')
      })
      .catch((err) => setLoadError(String(err)))
  }

  useEffect(() => {
    load()
    // The reconcile loop pushes full state snapshots when anything changes.
    Events.On(SandboxesChanged, (event) => {
      const payload = (event as { data?: DashboardState }).data
      if (payload) setState(payload)
    })
  }, [])

  const fetchServingPort = (id: string) => {
    SandboxService.ServingPort(id)
      .then(setServingPort)
      .catch(() => setServingPort(0))
  }

  const openDetail = (id: string) => {
    setSelected(id)
    setSshNotice('')
    SandboxService.SSHInfo(id)
      .then(setSshInfo)
      .catch(() => setSshInfo(null))
    fetchServingPort(id)
  }

  const closeDetail = () => {
    setSelected('')
    setSshInfo(null)
    setSshNotice('')
  }

  const openTerminal = () => {
    setSshNotice('')
    SandboxService.OpenTerminal(selected).catch((err) => setSshNotice(String(err)))
  }

  const clearFilters = () => {
    setQuery('')
    setStateFilter('')
  }

  // After a successful delete the box is gone: drop the confirmation, clear the
  // selection, and re-pull the dashboard so the row leaves the active list.
  const handleDeleted = () => {
    setDeleteTarget(null)
    closeDetail()
    load()
  }

  // After exposing a port, re-pull the serving port so the detail panel shows it.
  const handleExposed = () => {
    if (selected) fetchServingPort(selected)
  }

  const health = state?.health
  const unhealthy = !health || !health.ready
  const sandboxes = state?.sandboxes ?? []
  const visibleSandboxes = sandboxes.filter((sb) => showRemoved || (!sb.missing && !sb.deleted))
  const q = query.trim().toLowerCase()
  const filtered = visibleSandboxes.filter((sb) => {
    const matchesQuery = !q || sb.name.toLowerCase().includes(q)
    const matchesState = !stateFilter || sb.state === stateFilter
    return matchesQuery && matchesState
  })
  const selectedView = sandboxes.find((sb) => sb.id === selected) ?? null

  return (
    <main className="container">
      <header className="topbar">
        <div>
          <h1 className="title">Go Box</h1>
          <p className="subtitle">Cloud sandboxes on Fly Sprites</p>
        </div>
        <div className="topbar-actions">
          <button className="btn btn-ghost" onClick={() => setShowSettings(true)}>
            Settings
          </button>
          <button className="btn" onClick={() => setShowCreate(true)}>
            New box
          </button>
          <button className="btn btn-ghost" onClick={load}>
            Refresh
          </button>
        </div>
      </header>

      {(unhealthy || state?.liveError || loadError) && (
        <div className="banner" role="alert">
          <strong>Environment not ready</strong>
          <p>{health?.problem || state?.liveError || loadError}</p>
          <button className="btn btn-small" onClick={load}>
            Retry
          </button>
        </div>
      )}

      <div className="view-bar">
        <span className="tab tab-active">Sandboxes{state ? ` (${filtered.length})` : ''}</span>
        {state && sandboxes.length > 0 && (
          <label className="toggle">
            <input
              type="checkbox"
              checked={showRemoved}
              onChange={(e) => setShowRemoved(e.target.checked)}
            />
            <span className="switch" aria-hidden="true" />
            Show removed
          </label>
        )}
      </div>

      {!state && !loadError && <p className="muted">Loading…</p>}
      {state && (
        <SandboxTable
          allCount={sandboxes.length}
          visible={visibleSandboxes}
          filtered={filtered}
          selected={selected}
          onSelect={openDetail}
          query={query}
          onQueryChange={setQuery}
          stateFilter={stateFilter}
          onStateFilterChange={setStateFilter}
          onClearFilters={clearFilters}
        />
      )}
      {selected && selectedView && (
        <DetailPanel
          key={selected}
          view={selectedView}
          sshInfo={sshInfo}
          sshNotice={sshNotice}
          servingPort={servingPort}
          onOpenTerminal={openTerminal}
          onExposePort={() => setShowExposePort(true)}
          onDelete={() => setDeleteTarget(selectedView)}
          onClose={closeDetail}
        />
      )}

      <footer className="footer">
        <span className="muted">{health?.endpoint || 'api: not configured'}</span>
        <span className="muted">
          {state ? `fetched ${formatTime(state.fetchedAt)} · polling every ${state.pollIntervalSec ?? 5}s` : ''}
        </span>
      </footer>

      {showCreate && (
        <CreateModal onClose={() => setShowCreate(false)} onSubmitted={load} />
      )}

      {showSettings && (
        <SettingsModal onClose={() => setShowSettings(false)} />
      )}

      {deleteTarget && (
        <DeleteModal
          view={deleteTarget}
          onClose={() => setDeleteTarget(null)}
          onDeleted={handleDeleted}
        />
      )}

      {showExposePort && selected && (
        <ExposePortModal
          id={selected}
          onClose={() => setShowExposePort(false)}
          onExposed={handleExposed}
        />
      )}
    </main>
  )
}

export default App
