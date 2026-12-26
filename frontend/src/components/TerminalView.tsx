import { useEffect, useRef, useState } from 'react'
import { Call, Events } from '@wailsio/runtime'
import { Terminal } from '@xterm/xterm'
import { FitAddon } from '@xterm/addon-fit'
import '@xterm/xterm/css/xterm.css'

interface TerminalOutputPayload {
  sessionId: string
  data: string
}

interface TerminalExitPayload {
  sessionId: string
  exitCode: number
  error: string
}

interface Props {
  sandboxId: string
  sandboxName: string
}

function decodeBase64(b64: string): Uint8Array {
  const bin = atob(b64)
  const out = new Uint8Array(bin.length)
  for (let i = 0; i < bin.length; i++) {
    out[i] = bin.charCodeAt(i)
  }
  return out
}

// TerminalView mounts a live xterm.js terminal backed by a Sprites TTY exec
// session. Container resizes (window resize or sidebar toggle) are automatically
// fitted via FitAddon and forwarded to the remote PTY.
export function TerminalView({ sandboxId, sandboxName }: Props) {
  const hostRef = useRef<HTMLDivElement>(null)
  const [status, setStatus] = useState<'connecting' | 'connected' | 'exited' | 'error'>('connecting')
  const [errorMsg, setErrorMsg] = useState('')
  const [attempt, setAttempt] = useState(0)

  useEffect(() => {
    const host = hostRef.current
    if (!host) return

    let disposed = false
    let sessionId = ''
    // Buffer chunks that arrive between TerminalStart launching pumpTerminal
    // on the Go side and the JS promise resolving with sessionId.
    const pendingOutputs: TerminalOutputPayload[] = []

    const term = new Terminal({
      cursorBlink: true,
      fontSize: 13,
      lineHeight: 1.35,
      fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
      theme: {
        background: '#06070f',
        foreground: '#e8eaf2',
        cursor: '#5b8cff',
        cursorAccent: '#06070f',
        selectionBackground: 'rgba(91, 140, 255, 0.3)',
        black: '#10131f',
        brightBlack: '#4b5563',
        red: '#f87171',
        brightRed: '#fca5a5',
        green: '#34d399',
        brightGreen: '#6ee7b7',
        yellow: '#fbbf24',
        brightYellow: '#fde68a',
        blue: '#5b8cff',
        brightBlue: '#93c5fd',
        magenta: '#c084fc',
        brightMagenta: '#d8b4fe',
        cyan: '#22d3ee',
        brightCyan: '#67e8f9',
        white: '#e8eaf2',
        brightWhite: '#ffffff',
      },
    })

    const fitAddon = new FitAddon()
    term.loadAddon(fitAddon)
    term.open(host)
    fitAddon.fit()
    term.focus()

    setStatus('connecting')
    setErrorMsg('')

    const offOutput = Events.On('terminal:output', (event) => {
      if (disposed) return
      const payload = (event as { data?: TerminalOutputPayload }).data
      if (!payload) return
      if (!sessionId) {
        pendingOutputs.push(payload)
        return
      }
      if (payload.sessionId === sessionId) {
        term.write(decodeBase64(payload.data))
      }
    })

    const offExit = Events.On('terminal:exit', (event) => {
      if (disposed) return
      const payload = (event as { data?: TerminalExitPayload }).data
      if (!payload || !sessionId || payload.sessionId !== sessionId) return
      sessionId = ''
      setStatus('exited')
      const detail = payload.error ? payload.error : `exit ${payload.exitCode}`
      term.write(`\r\n\x1b[90m[session ended: ${detail}]\x1b[0m\r\n`)
    })

    const dataSub = term.onData((data) => {
      if (!sessionId || disposed) return
      Call.ByName('main.SandboxService.TerminalWrite', sessionId, data).catch(() => { })
    })

    let resizeTimer: number | undefined
    const ro = new ResizeObserver(() => {
      if (disposed) return
      window.clearTimeout(resizeTimer)
      resizeTimer = window.setTimeout(() => {
        if (disposed) return
        fitAddon.fit()
        if (sessionId) {
          Call.ByName('main.SandboxService.TerminalResize', sessionId, term.rows, term.cols).catch(
            () => { },
          )
        }
      }, 40)
    })
    ro.observe(host)

    Call.ByName('main.SandboxService.TerminalStart', sandboxId, term.rows || 24, term.cols || 80)
      .then((id) => {
        const sid = String(id)
        if (disposed) {
          Call.ByName('main.SandboxService.TerminalClose', sid).catch(() => { })
          return
        }
        sessionId = sid
        setStatus('connected')
        for (const chunk of pendingOutputs) {
          if (chunk.sessionId === sid) {
            term.write(decodeBase64(chunk.data))
          }
        }
        pendingOutputs.length = 0
        // Sync dimensions in case the container resized while connecting.
        fitAddon.fit()
        Call.ByName('main.SandboxService.TerminalResize', sid, term.rows, term.cols).catch(
          () => { },
        )
        term.focus()
      })
      .catch((err) => {
        if (disposed) return
        setStatus('error')
        setErrorMsg(String(err))
      })

    return () => {
      disposed = true
      window.clearTimeout(resizeTimer)
      ro.disconnect()
      dataSub.dispose()
      offOutput()
      offExit()
      if (sessionId) {
        Call.ByName('main.SandboxService.TerminalClose', sessionId).catch(() => { })
      }
      term.dispose()
    }
  }, [sandboxId, attempt])

  return (
    <section className="term-stage">
      {status === 'connecting' && (
        <div className="term-status muted">Connecting to {sandboxName}…</div>
      )}
      {status === 'error' && (
        <div className="term-status term-status-error">
          <span>{errorMsg}</span>
          <button className="btn btn-small" onClick={() => setAttempt((n) => n + 1)}>
            Retry
          </button>
        </div>
      )}
      {status === 'exited' && (
        <div className="term-status muted">
          <span>Session ended</span>
          <button className="btn btn-small btn-ghost" onClick={() => setAttempt((n) => n + 1)}>
            Reconnect
          </button>
        </div>
      )}
      <div className="term-host" ref={hostRef} />
    </section>
  )
}
