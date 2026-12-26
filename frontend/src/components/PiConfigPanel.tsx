import { useEffect, useState } from 'react'
import { Call } from '@wailsio/runtime'
import type { SandboxView } from '../../bindings/go-sbx'

interface PiProviderView {
  name: string
  baseUrl: string
  api: string
  apiKey: string
  models: string[]
}

interface PiConfigView {
  defaultProvider: string
  defaultModel: string
  providers: PiProviderView[]
}

interface Props {
  sandboxes: SandboxView[]
  selectedSandboxId: string
}

const DEFAULT_PROVIDER: PiProviderView = {
  name: 'sprites-openrouter',
  baseUrl: '',
  api: 'openai-completions',
  apiKey: 'sprites-gateway',
  models: [],
}

function parseModels(text: string): string[] {
  return text
    .split('\n')
    .map((line) => line.trim())
    .filter(Boolean)
}

// PiConfigPanel manages the models list and default model for the built-in
// sprites-openrouter provider. Saved changes apply to every new sandbox
// automatically, and can be injected into an existing sandbox on demand.
export function PiConfigPanel({ sandboxes, selectedSandboxId }: Props) {
  const [providerMeta, setProviderMeta] = useState<PiProviderView>(DEFAULT_PROVIDER)
  const [modelsText, setModelsText] = useState('')
  const [defaultModel, setDefaultModel] = useState('')
  const [loading, setLoading] = useState(true)
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState('')
  const [notice, setNotice] = useState('')

  const activeBoxes = sandboxes.filter((sb) => !sb.deleted && !sb.missing)
  const [targetBox, setTargetBox] = useState(selectedSandboxId || '')

  useEffect(() => {
    if (selectedSandboxId && activeBoxes.some((sb) => sb.id === selectedSandboxId)) {
      setTargetBox(selectedSandboxId)
    } else if (!targetBox && activeBoxes.length > 0) {
      setTargetBox(activeBoxes[0].id)
    }
  }, [selectedSandboxId, sandboxes])

  const applyLoaded = (cfg: PiConfigView) => {
    const prov =
      cfg.providers.find((p) => p.name === DEFAULT_PROVIDER.name) ??
      cfg.providers[0] ??
      DEFAULT_PROVIDER
    setProviderMeta(prov)
    setModelsText(prov.models.join('\n'))
    setDefaultModel(cfg.defaultModel)
  }

  useEffect(() => {
    Call.ByName('main.SandboxService.GetPiConfig')
      .then((res) => applyLoaded(res as PiConfigView))
      .catch((e) => setErr(String(e)))
      .finally(() => setLoading(false))
  }, [])

  const models = parseModels(modelsText)
  const effectiveDefaultModel = models.includes(defaultModel) ? defaultModel : (models[0] ?? '')

  const buildPayload = (): PiConfigView => ({
    defaultProvider: providerMeta.name,
    defaultModel: effectiveDefaultModel,
    providers: [
      {
        ...providerMeta,
        models,
      },
    ],
  })

  const save = () => {
    setErr('')
    setNotice('')
    setBusy(true)
    Call.ByName('main.SandboxService.SavePiConfig', buildPayload())
      .then(() => Call.ByName('main.SandboxService.GetPiConfig'))
      .then((res) => {
        applyLoaded(res as PiConfigView)
        setNotice('Saved — new sandboxes will use these models.')
      })
      .catch((e) => setErr(String(e)))
      .finally(() => setBusy(false))
  }

  const reset = () => {
    setErr('')
    setNotice('')
    setBusy(true)
    Call.ByName('main.SandboxService.ResetPiConfig')
      .then((res) => {
        applyLoaded(res as PiConfigView)
        setNotice('Reset to built-in defaults.')
      })
      .catch((e) => setErr(String(e)))
      .finally(() => setBusy(false))
  }

  const saveAndInject = () => {
    if (!targetBox) return
    setErr('')
    setNotice('')
    setBusy(true)
    Call.ByName('main.SandboxService.SavePiConfig', buildPayload())
      .then(() => Call.ByName('main.SandboxService.ApplyPiConfig', targetBox))
      .then(() => {
        const box = activeBoxes.find((b) => b.id === targetBox)
        setNotice(`Injected models.json & settings.json into ${box?.name || targetBox}.`)
      })
      .catch((e) => setErr(String(e)))
      .finally(() => setBusy(false))
  }

  return (
    <section className="card">
      <h2>Pi Models</h2>
      <p className="muted hint">
        Overrides the models written to <code>/home/sprite/.pi/agent/models.json</code> and{' '}
        <code>settings.json</code> for new sandboxes, or inject directly into an existing box.
      </p>

      {loading ? (
        <p className="muted hint">Loading configuration…</p>
      ) : (
        <>
          <label className="field">
            Models <span className="muted">(one OpenRouter model ID per line)</span>
            <textarea
              rows={4}
              value={modelsText}
              onChange={(e) => {
                setModelsText(e.target.value)
                setNotice('')
              }}
              placeholder={'qwen/qwen4-35b-a3b\nminimax/minimax-m4'}
              spellCheck={false}
              disabled={busy}
            />
          </label>

          <label className="field">
            Default model
            <select
              value={effectiveDefaultModel}
              onChange={(e) => {
                setDefaultModel(e.target.value)
                setNotice('')
              }}
              disabled={busy || models.length === 0}
            >
              {models.map((m) => (
                <option key={m} value={m}>
                  {m}
                </option>
              ))}
            </select>
          </label>

          <div className="pi-actions">
            <button type="button" className="btn btn-small" onClick={save} disabled={busy}>
              Save defaults
            </button>
            <button
              type="button"
              className="btn btn-small btn-ghost"
              onClick={reset}
              disabled={busy}
            >
              Reset defaults
            </button>
          </div>

          {activeBoxes.length > 0 && (
            <div className="pi-inject">
              <h3>Inject into existing sandbox</h3>
              <div className="pi-inject-row">
                <select
                  value={targetBox}
                  onChange={(e) => setTargetBox(e.target.value)}
                  disabled={busy}
                >
                  {activeBoxes.map((sb) => (
                    <option key={sb.id} value={sb.id}>
                      {sb.name || sb.id} ({sb.state})
                    </option>
                  ))}
                </select>
                <button
                  type="button"
                  className="btn btn-small"
                  onClick={saveAndInject}
                  disabled={busy || !targetBox}
                >
                  {busy ? 'Injecting…' : 'Save & Inject'}
                </button>
              </div>
            </div>
          )}

          {err && <p className="error">{err}</p>}
          {notice && <p className="muted hint">{notice}</p>}
        </>
      )}
    </section>
  )
}
