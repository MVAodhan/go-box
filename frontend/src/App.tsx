import { useEffect, useState } from 'react'
import { Events } from '@wailsio/runtime'
import { SandboxService } from '../bindings/go-sbx'
import type {
  AppSettings,
  DashboardState,
  Operation,
  SandboxDetail,
  SnapshotView,
  SSHInfo,
} from '../bindings/go-sbx'
import { OperationUpdated, SandboxesChanged, SnapshotsChanged } from '../bindings/events'
import { ActivityTab } from './components/ActivityTab'
import { DeleteConfirmModal } from './components/ConfirmModals'
import { CreateModal } from './components/CreateModal'
import { DetailPanel } from './components/DetailPanel'
import { SandboxTable } from './components/SandboxTable'
import { SettingsModal } from './components/SettingsModal'
import { SnapshotsTab } from './components/SnapshotsTab'
import { formatTime } from './components/ui'

type Tab = 'sandboxes' | 'activity' | 'snapshots'

function App() {
  const [state, setState] = useState<DashboardState | null>(null)
  const [loadError, setLoadError] = useState('')
  const [selected, setSelected] = useState('')
  const [detail, setDetail] = useState<SandboxDetail | null>(null)
  const [detailLoading, setDetailLoading] = useState(false)
  const [detailError, setDetailError] = useState('')
  const [sshInfo, setSshInfo] = useState<SSHInfo | null>(null)
  const [sshNotice, setSshNotice] = useState('')

  const [ops, setOps] = useState<Operation[]>([])
  // Bumped on every operation event so detail-panel sections refetch.
  const [opsTick, setOpsTick] = useState(0)
  const [snapshots, setSnapshots] = useState<SnapshotView[]>([])

  const [tab, setTab] = useState<Tab>('sandboxes')
  const [showRemoved, setShowRemoved] = useState(false)
  const [query, setQuery] = useState('')
  const [stateFilter, setStateFilter] = useState('')
  const [agentFilter, setAgentFilter] = useState('')
  const [runtimeFilter, setRuntimeFilter] = useState('')
  const [opFilter, setOpFilter] = useState('')

  const [showCreate, setShowCreate] = useState(false)
  // Snapshot id pre-selected in the create modal when launched from the
  // Snapshots tab; null for ordinary creates.
  const [createSnapshotId, setCreateSnapshotId] = useState<string | null>(null)
  const [confirmDelete, setConfirmDelete] = useState(false)

  const [showSettings, setShowSettings] = useState(false)
  const [appSettings, setAppSettings] = useState<AppSettings | null>(null)

  const load = () => {
    SandboxService.Dashboard()
      .then((s) => {
        setState(s)
        setLoadError('')
      })
      .catch((err) => setLoadError(String(err)))
  }

  const loadOps = () => {
    SandboxService.RecentOperations(20)
      .then((list) => setOps(list ?? []))
      .catch(console.error)
  }

  const upsertOp = (op: Operation) => {
    setOps((prev) =>
      prev.some((o) => o.id === op.id) ? prev.map((o) => (o.id === op.id ? op : o)) : [op, ...prev],
    )
    setOpsTick((t) => t + 1)
  }

  useEffect(() => {
    load()
    loadOps()
    // Instant paint from the local snapshot registry; events keep it fresh.
    SandboxService.ListSnapshots()
      .then((list) => setSnapshots(list ?? []))
      .catch(console.error)
    // The reconcile loop pushes full state snapshots when anything changes.
    Events.On(SandboxesChanged, (event) => {
      const payload = (event as { data?: DashboardState }).data
      if (payload) setState(payload)
    })
    Events.On(OperationUpdated, (event) => {
      const op = (event as { data?: Operation }).data
      if (op) upsertOp(op)
    })
    Events.On(SnapshotsChanged, (event) => {
      const payload = (event as { data?: SnapshotView[] }).data
      if (payload) setSnapshots(payload)
    })
  }, [])

  // Keep the snapshot registry warm whenever operations complete.
  useEffect(() => {
    SandboxService.RefreshSnapshots()
      .then((list) => setSnapshots(list ?? []))
      .catch(console.error)
  }, [opsTick])

  const openDetail = (id: string) => {
    setSelected(id)
    setDetail(null)
    setDetailError('')
    setSshNotice('')
    setDetailLoading(true)
    SandboxService.GetSandbox(id)
      .then((d) => setDetail(d))
      .catch((err) => setDetailError(String(err)))
      .finally(() => setDetailLoading(false))
    SandboxService.SSHInfo(id)
      .then(setSshInfo)
      .catch(() => setSshInfo(null))
  }

  const closeDetail = () => {
    setSelected('')
    setDetail(null)
    setDetailError('')
    setConfirmDelete(false)
  }

  const pauseBox = () => {
    setDetailError('')
    SandboxService.PauseSandbox(selected).catch((err) => setDetailError(String(err)))
  }

  const resumeBox = () => {
    setDetailError('')
    SandboxService.ResumeSandbox(selected).catch((err) => setDetailError(String(err)))
  }

  const confirmDeleteNow = () => {
    SandboxService.DeleteSandbox(selected)
      .then(() => closeDetail())
      .catch((err) => {
        setConfirmDelete(false)
        setDetailError(String(err))
      })
  }

  const openTerminal = () => {
    setSshNotice('')
    SandboxService.OpenTerminal(selected).catch((err) => setSshNotice(String(err)))
  }

  const clearFilters = () => {
    setQuery('')
    setStateFilter('')
    setAgentFilter('')
    setRuntimeFilter('')
  }

  const health = state?.health
  const unhealthy = !health || !health.ready
  const sandboxes = state?.sandboxes ?? []
  const visibleSandboxes = sandboxes.filter((sb) => showRemoved || (!sb.missing && !sb.deleted))
  const runningOps = ops.filter((o) => o.status === 'running')
  const distinctAgents = [...new Set(sandboxes.map((sb) => sb.agent).filter(Boolean))].sort()
  const distinctRuntimes = [...new Set(sandboxes.map((sb) => sb.runtime).filter(Boolean))].sort()
  const q = query.trim().toLowerCase()
  const filtered = visibleSandboxes.filter((sb) => {
    const matchesQuery =
      !q ||
      [sb.name, sb.displayName, sb.notes, sb.tags].some((v) => v.toLowerCase().includes(q))
    const matchesState = !stateFilter || sb.state === stateFilter
    const matchesAgent = !agentFilter || sb.agent === agentFilter
    const matchesRuntime = !runtimeFilter || sb.runtime === runtimeFilter
    return matchesQuery && matchesState && matchesAgent && matchesRuntime
  })
  const opNames = [...new Set(ops.map((o) => o.sandboxName))].sort()
  const shownOps = opFilter ? ops.filter((o) => o.sandboxName === opFilter) : ops
  const deleteLabel = detail?.view.displayName || detail?.view.name || selected
  const deleteId = detail?.view.id || selected

  return (
    <main className="container">
      <header className="topbar">
        <div>
          <h1 className="title">Go Box</h1>
          <p className="subtitle">Cloud sandboxes on Upstash Box</p>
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

      {runningOps.length > 0 && (
        <div className="banner banner-info">
          In progress: {runningOps.map((o) => `${o.op} ${o.sandboxName}`).join(', ')}…
        </div>
      )}

      <div className="view-bar">
        <nav className="tabs">
          <button
            className={tab === 'sandboxes' ? 'tab tab-active' : 'tab'}
            onClick={() => setTab('sandboxes')}
          >
            Sandboxes{state ? ` (${filtered.length})` : ''}
          </button>
          <button
            className={tab === 'activity' ? 'tab tab-active' : 'tab'}
            onClick={() => setTab('activity')}
          >
            Activity{ops.length ? ` (${ops.length})` : ''}
          </button>
          <button
            className={tab === 'snapshots' ? 'tab tab-active' : 'tab'}
            onClick={() => setTab('snapshots')}
          >
            Snapshots{snapshots.length ? ` (${snapshots.length})` : ''}
          </button>
        </nav>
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

      {tab === 'sandboxes' && (
        <>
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
              agentFilter={agentFilter}
              onAgentFilterChange={setAgentFilter}
              distinctAgents={distinctAgents}
              runtimeFilter={runtimeFilter}
              onRuntimeFilterChange={setRuntimeFilter}
              distinctRuntimes={distinctRuntimes}
              onClearFilters={clearFilters}
            />
          )}
          {selected && (
            <DetailPanel
              key={selected}
              id={selected}
              detail={detail}
              loading={detailLoading}
              loadError={detailError}
              sshInfo={sshInfo}
              sshNotice={sshNotice}
              refreshKey={opsTick}
              onPause={pauseBox}
              onResume={resumeBox}
              onRequestDelete={() => setConfirmDelete(true)}
              onOpenTerminal={openTerminal}
              onClose={closeDetail}
            />
          )}
        </>
      )}

      {tab === 'activity' && (
        <ActivityTab
          ops={shownOps}
          opNames={opNames}
          opFilter={opFilter}
          onOpFilterChange={setOpFilter}
        />
      )}

      {tab === 'snapshots' && (
        <SnapshotsTab
          snapshots={snapshots}
          onCreateFrom={(id) => {
            setCreateSnapshotId(id)
            setShowCreate(true)
          }}
          onMutated={() => {
            SandboxService.RefreshSnapshots()
              .then((list) => setSnapshots(list ?? []))
              .catch(console.error)
          }}
        />
      )}

      <footer className="footer">
        <span className="muted">{health?.endpoint || 'api: not configured'}</span>
        <span className="muted">
          {state
            ? `fetched ${formatTime(state.fetchedAt)} · polling every ${state.pollIntervalSec ?? 5}s`
            : ''}
        </span>
      </footer>

      {showCreate && (
        <CreateModal
          defaultRuntime={appSettings?.defaultRuntime}
          defaultSize={appSettings?.defaultSize}
          initialSnapshotId={createSnapshotId ?? undefined}
          initialMode={createSnapshotId ? 'snapshot' : 'fresh'}
          onClose={() => {
            setShowCreate(false)
            setCreateSnapshotId(null)
          }}
          onSubmitted={loadOps}
        />
      )}

      {confirmDelete && (
        <DeleteConfirmModal
          label={deleteLabel}
          boxId={deleteId}
          onCancel={() => setConfirmDelete(false)}
          onConfirm={confirmDeleteNow}
        />
      )}

      {showSettings && (
        <SettingsModal
          onClose={() => setShowSettings(false)}
          onSaved={(s) => setAppSettings(s)}
        />
      )}
    </main>
  )
}

export default App
