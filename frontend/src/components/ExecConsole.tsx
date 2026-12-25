import { useEffect, useRef, useState } from 'react'
import { Call } from '@wailsio/runtime'
import { Message, MessageContent, MessageGroup } from './ui/message'

// One-shot exec result, mirroring the Go DTO in service_types.go. Called by
// name (main.SandboxService.ExecCommand) so no binding regeneration is needed;
// switch to the generated client once bindings include ExecCommand.
interface ExecResult {
  stdout: string
  stderr: string
  exitCode: number
}

interface Entry {
  id: number
  command: string
  pending?: boolean
  result?: ExecResult
  error?: string
}

interface Props {
  sandboxId: string
  sandboxName: string
}

function CopyIcon() {
  return (
    <svg
      width="13"
      height="13"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      <rect x="9" y="9" width="13" height="13" rx="2" ry="2" />
      <path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1" />
    </svg>
  )
}

function ArrowUpIcon() {
  return (
    <svg
      width="15"
      height="15"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2.2"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      <line x1="12" y1="19" x2="12" y2="5" />
      <polyline points="5 12 12 5 19 12" />
    </svg>
  )
}

// ExecConsole runs one-shot commands inside the selected sandbox over a Sprites
// exec session. Starts centered with a greeting and rounded prompt box; after
// the first submission it transitions into a full-height scrollable thread with
// the prompt pinned to the bottom.
export function ExecConsole({ sandboxId, sandboxName }: Props) {
  const [entries, setEntries] = useState<Entry[]>([])
  const [draft, setDraft] = useState('')
  const [busy, setBusy] = useState(false)
  const [copiedKey, setCopiedKey] = useState('')
  const endRef = useRef<HTMLDivElement>(null)
  const textareaRef = useRef<HTMLTextAreaElement>(null)

  const hasEntries = entries.length > 0

  useEffect(() => {
    if (hasEntries) {
      endRef.current?.scrollIntoView({ behavior: 'smooth' })
    }
  }, [entries, hasEntries])

  // Auto-size the composer textarea up to a sensible ceiling so single-line
  // commands stay compact while multi-line scripts expand smoothly.
  useEffect(() => {
    const el = textareaRef.current
    if (!el) return
    el.style.height = 'auto'
    el.style.height = `${Math.min(el.scrollHeight, 160)}px`
  }, [draft])

  const copyText = (key: string, text: string) => {
    if (!text) return
    navigator.clipboard
      .writeText(text)
      .then(() => {
        setCopiedKey(key)
        setTimeout(() => setCopiedKey((cur) => (cur === key ? '' : cur)), 1500)
      })
      .catch(() => { })
  }

  const submit = () => {
    const command = draft.trim()
    if (!command || busy) return
    setBusy(true)
    setDraft('')
    const entryId = Date.now()
    setEntries((prev) => [...prev, { id: entryId, command, pending: true }])
    Call.ByName('main.SandboxService.ExecCommand', sandboxId, command)
      .then((res) =>
        setEntries((prev) =>
          prev.map((e) =>
            e.id === entryId ? { ...e, pending: false, result: res as ExecResult } : e,
          ),
        ),
      )
      .catch((err) =>
        setEntries((prev) =>
          prev.map((e) =>
            e.id === entryId ? { ...e, pending: false, error: String(err) } : e,
          ),
        ),
      )
      .finally(() => setBusy(false))
  }

  const canSend = !busy && draft.trim().length > 0

  const composer = (
    <form
      className="exec-composer-box"
      onSubmit={(e) => {
        e.preventDefault()
        submit()
      }}
    >
      <textarea
        ref={textareaRef}
        className="exec-input"
        value={draft}
        onChange={(e) => setDraft(e.target.value)}
        onKeyDown={(e) => {
          if (e.key === 'Enter' && !e.shiftKey) {
            e.preventDefault()
            submit()
          }
        }}
        placeholder={`Run a command in ${sandboxName}…`}
        rows={1}
        spellCheck={false}
        autoFocus
      />
      <div className="exec-composer-bar">
        <button
          className={'exec-send' + (canSend ? ' exec-send-ready' : '')}
          type="submit"
          disabled={!canSend}
          title={busy ? 'Running…' : 'Run command (Enter)'}
          aria-label="Run command"
        >
          <ArrowUpIcon />
        </button>
      </div>
    </form>
  )

  if (!hasEntries) {
    return (
      <section className="exec-stage exec-stage-empty">
        <div className="exec-hero">
          <h2 className="exec-greeting">Run a command in {sandboxName}</h2>
          {composer}
        </div>
      </section>
    )
  }

  return (
    <section className="exec-stage">
      <div className="exec-thread">
        {entries.map((entry) => {
          const combinedOutput = entry.result
            ? [entry.result.stdout, entry.result.stderr].filter(Boolean).join('\n')
            : ''
          const cmdCopyKey = `cmd-${entry.id}`
          const outCopyKey = `out-${entry.id}`
          return (
            <MessageGroup key={entry.id} className="exec-turn">
              <Message align="end">
                <MessageContent>
                  <div className="exec-user-wrap">
                    <pre className="exec-bubble mono">{entry.command}</pre>
                    <div className="exec-msg-actions exec-msg-actions-end">
                      <button
                        type="button"
                        className="exec-action-icon"
                        title={copiedKey === cmdCopyKey ? 'Copied!' : 'Copy command'}
                        onClick={() => copyText(cmdCopyKey, entry.command)}
                      >
                        {copiedKey === cmdCopyKey ? '✓' : <CopyIcon />}
                      </button>
                    </div>
                  </div>
                </MessageContent>
              </Message>

              <Message>
                <MessageContent>
                  <div className="exec-reply">
                    {entry.pending && <p className="muted hint">Running…</p>}
                    {entry.error && <p className="error">{entry.error}</p>}
                    {entry.result && (
                      <>
                        {entry.result.stdout && (
                          <pre className="exec-out mono">{entry.result.stdout}</pre>
                        )}
                        {entry.result.stderr && (
                          <pre className="exec-out exec-stderr mono">{entry.result.stderr}</pre>
                        )}
                        {!entry.result.stdout && !entry.result.stderr && (
                          <p className="muted hint">(no output)</p>
                        )}
                        <div className="exec-msg-actions">
                          {combinedOutput && (
                            <button
                              type="button"
                              className="exec-action-icon"
                              title={copiedKey === outCopyKey ? 'Copied!' : 'Copy output'}
                              onClick={() => copyText(outCopyKey, combinedOutput)}
                            >
                              {copiedKey === outCopyKey ? '✓' : <CopyIcon />}
                            </button>
                          )}
                          <span
                            className={
                              'exec-exit' +
                              (entry.result.exitCode !== 0 ? ' exec-exit-nonzero' : '')
                            }
                          >
                            exit {entry.result.exitCode}
                          </span>
                        </div>
                      </>
                    )}
                  </div>
                </MessageContent>
              </Message>
            </MessageGroup>
          )
        })}
        <div ref={endRef} />
      </div>

      <div className="exec-dock">
        {composer}
        <p className="exec-footnote muted">Runs via sh -c · Enter to run, Shift+Enter for newline</p>
      </div>
    </section>
  )
}
