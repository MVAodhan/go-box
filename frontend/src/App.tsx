import { useEffect, useState } from 'react'
import { Events } from '@wailsio/runtime'
import { SandboxService } from '../bindings/go-sbx'
import type { DashboardState, SandboxView, SSHInfo } from '../bindings/go-sbx'
import { SandboxesChanged } from '../bindings/events'
import { CreateModal } from './components/CreateModal'
import { DeleteModal } from './components/DeleteModal'
import { ExecConsole } from './components/ExecConsole'
import { TerminalView } from './components/TerminalView'
import { DetailPanel } from './components/DetailPanel'
import { ExposePortModal } from './components/ExposePortModal'
import { SandboxList } from './components/SandboxList'
import { SettingsPanel } from './components/SettingsPanel'
import { STATES } from './components/ui'
import { GearIcon, XIcon } from './components/icons'

function App() {
  const [state, setState] = useState<DashboardState | null>(null)
  const [loadError, setLoadError] = useState('')
  const [selected, setSelected] = useState('')
  const [sshInfo, setSshInfo] = useState<SSHInfo | null>(null)
  const [sshNotice, setSshNotice] = useState('')

  const [sidebarOpen, setSidebarOpen] = useState(true)
  const [showConfig, setShowConfig] = useState(false)
  const [detailsOpen, setDetailsOpen] = useState(false)
  const [interactionMode, setInteractionMode] = useState<'console' | 'terminal'>('console')
  const [showRemoved, setShowRemoved] = useState(false)
  const [query, setQuery] = useState('')
  const [stateFilter, setStateFilter] = useState('')

  const [showCreate, setShowCreate] = useState(false)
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
    setShowConfig(false)
    setDetailsOpen(true)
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
  // selection, and re-pull the dashboard so the card leaves the active list.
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
    <div className="shell">
      {sidebarOpen && (
        <aside className="sidebar">
          {/* Icon actions pinned to the top-right, opposite the macOS window
              controls so neither covers the other. */}
          <div className="sidebar-actions">
            <button className="sidebar-action" title="Refresh" onClick={load}>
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
                <polyline points="23 4 23 10 17 10" />
                <path d="M20.49 15a9 9 0 1 1-2.12-9.36L23 10" />
              </svg>
            </button>
            <button
              className="sidebar-action"
              title="New box"
              onClick={() => setShowCreate(true)}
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
                <line x1="12" y1="5" x2="12" y2="19" />
                <line x1="5" y1="12" x2="19" y2="12" />
              </svg>
            </button>
            <button
              className={
                'sidebar-action' + (showConfig ? ' sidebar-action-active' : '')
              }
              title={showConfig ? 'Hide configuration' : 'Configuration'}
              onClick={() => setShowConfig((v) => !v)}
            >
              <GearIcon />
            </button>
          </div>
          <div className="sidebar-head">
            <p className="subtitle">Cloud sandboxes on Fly Sprites</p>
          </div>
          <div className="sidebar-tools">
            <input
              className="search"
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              placeholder="Search name…"
              spellCheck={false}
            />
            <select value={stateFilter} onChange={(e) => setStateFilter(e.target.value)}>
              <option value="">All states</option>
              {STATES.map((s) => (
                <option key={s} value={s}>
                  {s}
                </option>
              ))}
            </select>
          </div>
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
          <SandboxList
            allCount={sandboxes.length}
            visible={visibleSandboxes}
            filtered={filtered}
            selected={selected}
            onSelect={openDetail}
            onClearFilters={clearFilters}
          />
        </aside>
      )}

      {/* Floating panel toggle pinned to the bottom-left corner. */}
      <button
        className="sidebar-toggle"
        title={sidebarOpen ? 'Hide the boxes panel' : 'Show the boxes panel'}
        onClick={() => setSidebarOpen((v) => !v)}
      >
        <svg
          width="14"
          height="14"
          viewBox="0 0 16 16"
          fill="none"
          stroke="currentColor"
          strokeWidth="1.5"
          aria-hidden="true"
        >
          <rect x="1.75" y="1.75" width="12.5" height="12.5" rx="2" />
          <line x1="6.25" y1="1.75" x2="6.25" y2="14.25" />
        </svg>
      </button>

      <main className="content">
        <div className="content-inner">
          {(unhealthy || state?.liveError || loadError) && (
            <div className="banner" role="alert">
              <strong>Environment not ready</strong>
              <p>{health?.problem || state?.liveError || loadError}</p>
              <button className="btn btn-small" onClick={load}>
                Retry
              </button>
            </div>
          )}

          {!state && !loadError && <p className="muted">Loading…</p>}

          {showConfig ? (
            <div className="content-scroll">
              <SettingsPanel sandboxes={sandboxes} selectedSandboxId={selected} />
            </div>
          ) : selectedView ? (
            <>
              <div className="mode-bar">
                <div className="mode-switch" role="tablist" aria-label="Interaction mode">
                  <button
                    type="button"
                    role="tab"
                    aria-selected={interactionMode === 'console'}
                    className={
                      'mode-btn' + (interactionMode === 'console' ? ' mode-btn-active' : '')
                    }
                    onClick={() => setInteractionMode('console')}
                  >
                    Console
                  </button>
                  <button
                    type="button"
                    role="tab"
                    aria-selected={interactionMode === 'terminal'}
                    className={
                      'mode-btn' + (interactionMode === 'terminal' ? ' mode-btn-active' : '')
                    }
                    onClick={() => setInteractionMode('terminal')}
                  >
                    Terminal
                  </button>
                </div>
              </div>
              {interactionMode === 'console' ? (
                <ExecConsole
                  key={selectedView.id}
                  sandboxId={selectedView.id}
                  sandboxName={selectedView.name || selectedView.id}
                />
              ) : (
                <TerminalView
                  key={selectedView.id}
                  sandboxId={selectedView.id}
                  sandboxName={selectedView.name || selectedView.id}
                />
              )}
            </>
          ) : (
            state && (
              <div className="content-empty muted">
                Select a box in the left panel to open its console.
              </div>
            )
          )}
        </div>
      </main>

      {/* Right-hand drawer with the selected box's details and actions. */}
      {detailsOpen && (
        <aside className="details-drawer">
          {selectedView ? (
            <DetailPanel
              key={selectedView.id}
              view={selectedView}
              sshInfo={sshInfo}
              sshNotice={sshNotice}
              servingPort={servingPort}
              onOpenTerminal={openTerminal}
              onExposePort={() => setShowExposePort(true)}
              onDelete={() => setDeleteTarget(selectedView)}
              onClose={() => setDetailsOpen(false)}
            />
          ) : (
            <>
              <div className="detail-head">
                <h2>Details</h2>
                <button
                  className="detail-icon-btn"
                  title="Close"
                  onClick={() => setDetailsOpen(false)}
                >
                  <XIcon />
                </button>
              </div>
              <div className="sidebar-empty muted">
                Select a box in the left panel to see its details and actions.
              </div>
            </>
          )}
        </aside>
      )}

      {/* Gear toggle for the details drawer. Hidden while the drawer is open
          (its X button closes it) and parked top-right while closed. */}
      {!detailsOpen && (
        <button
          className="details-toggle details-toggle-closed"
          title="Show the details panel"
          onClick={() => setDetailsOpen(true)}
        >
          <GearIcon />
        </button>
      )}

      {showCreate && (
        <CreateModal onClose={() => setShowCreate(false)} onSubmitted={load} />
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
    </div>
  )
}

export default App
