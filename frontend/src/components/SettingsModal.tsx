import { useEffect, useState } from 'react'
import { SandboxService } from '../../bindings/go-sbx'
import type { AppSettings } from '../../bindings/go-sbx'
import { RUNTIMES, SIZES } from './ui'

interface Props {
  onClose: () => void
  onSaved: (settings: AppSettings) => void
}

export function SettingsModal({ onClose, onSaved }: Props) {
  const [form, setForm] = useState<AppSettings | null>(null)
  const [pollInput, setPollInput] = useState('')
  const [err, setErr] = useState('')
  const [savedMsg, setSavedMsg] = useState('')
  const [busy, setBusy] = useState(false)

  const [keyStored, setKeyStored] = useState<boolean | null>(null)
  const [newKey, setNewKey] = useState('')
  const [keyErr, setKeyErr] = useState('')

  useEffect(() => {
    SandboxService.Settings()
      .then((s) => {
        setForm(s)
        setPollInput(String(s.pollIntervalSec))
      })
      .catch((e) => setErr(String(e)))
    SandboxService.KeyStored()
      .then(setKeyStored)
      .catch(() => setKeyStored(false))
  }, [])

  const saveKey = () => {
    setKeyErr('')
    SandboxService.SaveBoxKey(newKey.trim())
      .then(() => {
        setNewKey('')
        return SandboxService.KeyStored()
      })
      .then(setKeyStored)
      .catch((e) => setKeyErr(String(e)))
  }

  const clearKey = () => {
    setKeyErr('')
    SandboxService.ClearBoxKey()
      .then(() => setKeyStored(false))
      .catch((e) => setKeyErr(String(e)))
  }

  const save = () => {
    if (!form) return
    const sec = parseInt(pollInput, 10)
    if (Number.isNaN(sec)) {
      setErr('Poll interval must be a number of seconds')
      return
    }
    setBusy(true)
    setErr('')
    setSavedMsg('')
    SandboxService.SaveSettings({ ...form, pollIntervalSec: sec })
      .then((s) => {
        setSavedMsg('Saved')
        onSaved(s)
      })
      .catch((e) => setErr(String(e)))
      .finally(() => setBusy(false))
  }

  return (
    <div className="modal-overlay" onClick={onClose}>
      <div className="modal card" onClick={(e) => e.stopPropagation()}>
        <h2>Settings</h2>
        {!form && !err && <p className="muted">Loading…</p>}
        {err && <p className="error">{err}</p>}
        {form && (
          <>
            <label className="field">
              Poll interval (seconds)
              <input
                value={pollInput}
                onChange={(e) => setPollInput(e.target.value)}
                inputMode="numeric"
                spellCheck={false}
              />
            </label>
            <div className="row">
              <label className="field">
                Default runtime
                <select
                  value={form.defaultRuntime}
                  onChange={(e) => setForm({ ...form, defaultRuntime: e.target.value })}
                >
                  {RUNTIMES.map((r) => (
                    <option key={r} value={r}>
                      {r}
                    </option>
                  ))}
                </select>
              </label>
              <label className="field">
                Default size
                <select
                  value={form.defaultSize}
                  onChange={(e) => setForm({ ...form, defaultSize: e.target.value })}
                >
                  {SIZES.map((s) => (
                    <option key={s} value={s}>
                      {s}
                    </option>
                  ))}
                </select>
              </label>
            </div>
            <h3>Box API key</h3>
            <p className="muted hint">
              {keyStored === null
                ? 'Checking keychain…'
                : keyStored
                  ? 'A key is stored in the macOS keychain.'
                  : 'No key stored yet.'}{' '}
              The environment variable takes precedence when set.
            </p>
            <label className="field">
              {keyStored ? 'Replace stored key' : 'Store key in keychain'}
              <input
                type="password"
                value={newKey}
                onChange={(e) => setNewKey(e.target.value)}
                placeholder="box_…"
                autoComplete="off"
                spellCheck={false}
              />
            </label>
            <div className="row">
              <button className="btn btn-small" onClick={saveKey} disabled={!newKey.trim()}>
                Save key
              </button>
              <button
                className="btn btn-small btn-ghost"
                onClick={clearKey}
                disabled={keyStored !== true}
              >
                Forget stored key
              </button>
            </div>
            {keyErr && <p className="error">{keyErr}</p>}
            <p className="muted hint">
              Defaults pre-fill the create dialog. Keys are never written to the local database.
            </p>
          </>
        )}
        {savedMsg && <p className="muted hint">{savedMsg}</p>}
        <div className="modal-actions">
          <button className="btn btn-ghost" onClick={onClose}>
            Close
          </button>
          <button className="btn" onClick={save} disabled={!form || busy}>
            {busy ? 'Saving…' : 'Save'}
          </button>
        </div>
      </div>
    </div>
  )
}
