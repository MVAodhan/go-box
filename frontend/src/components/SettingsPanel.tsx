import { useEffect, useState } from 'react'
import { SandboxService } from '../../bindings/go-sbx'
import type { SandboxView } from '../../bindings/go-sbx'
import { PiConfigPanel } from './PiConfigPanel'

interface Props {
  sandboxes: SandboxView[]
  selectedSandboxId: string
}

// SettingsPanel manages the Sprites organization token stored in the macOS
// keychain and the Pi models/providers configuration. It lives inline in the
// center panel rather than in a modal.
export function SettingsPanel({ sandboxes, selectedSandboxId }: Props) {
  const [keyStored, setKeyStored] = useState<boolean | null>(null)
  const [newKey, setNewKey] = useState('')
  const [err, setErr] = useState('')
  const [savedMsg, setSavedMsg] = useState('')

  useEffect(() => {
    SandboxService.KeyStored()
      .then(setKeyStored)
      .catch(() => setKeyStored(false))
  }, [])

  const saveKey = () => {
    setErr('')
    setSavedMsg('')
    SandboxService.SaveSpritesToken(newKey.trim())
      .then(() => {
        setNewKey('')
        setSavedMsg('Saved')
        return SandboxService.KeyStored()
      })
      .then(setKeyStored)
      .catch((e) => setErr(String(e)))
  }

  const clearKey = () => {
    setErr('')
    setSavedMsg('')
    SandboxService.ClearSpritesToken()
      .then(() => {
        setKeyStored(false)
        setSavedMsg('Forgotten')
      })
      .catch((e) => setErr(String(e)))
  }

  return (
    <>
      <section className="card">
        <h2>Configuration</h2>
        <h3>Sprites token</h3>
        <p className="muted hint">
          {keyStored === null
            ? 'Checking keychain…'
            : keyStored
              ? 'A token is stored in the macOS keychain.'
              : 'No token stored yet.'}{' '}
          Create one at fly.io/dashboard/&lt;org&gt;/sprites/tokens. The environment
          variable (SPRITES_TOKEN) takes precedence when set.
        </p>
        <label className="field">
          {keyStored ? 'Replace stored token' : 'Store token in keychain'}
          <input
            type="password"
            value={newKey}
            onChange={(e) => setNewKey(e.target.value)}
            placeholder="Sprites organization token"
            autoComplete="off"
            spellCheck={false}
          />
        </label>
        <div className="row">
          <button className="btn btn-small" onClick={saveKey} disabled={!newKey.trim()}>
            Save token
          </button>
          <button
            className="btn btn-small btn-ghost"
            onClick={clearKey}
            disabled={keyStored !== true}
          >
            Forget stored token
          </button>
        </div>
        {err && <p className="error">{err}</p>}
        {savedMsg && <p className="muted hint">{savedMsg}</p>}
        <p className="muted hint">Tokens are never written to the local database.</p>
      </section>

      <PiConfigPanel sandboxes={sandboxes} selectedSandboxId={selectedSandboxId} />
    </>
  )
}
