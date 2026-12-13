// Shared presentational helpers and option lists for the sandbox UI
// components.

// Runtime and size options mirror the Upstash Box SDK type definitions.
export const RUNTIMES = [
  'node',
  'python',
  'golang',
  'ruby',
  'rust',
  'node-alpine',
  'python-alpine',
  'golang-alpine',
  'ruby-alpine',
  'rust-alpine',
]
export const SIZES = ['small', 'medium', 'large']

// Suggested model IDs per harness, drawn from the @upstash/box SDK model
// enums and the official docs examples. Free text stays allowed: models are
// provider-prefixed strings (<provider>/<model>), and OpenRouter models use
// openrouter/<vendor>/<model>. Provider API keys live in the Upstash Console,
// never in this app.
export const MODEL_SUGGESTIONS: Record<string, string[]> = {
  'claude-code': [
    'anthropic/claude-sonnet-4-5',
    'anthropic/claude-opus-4-5',
    'openrouter/anthropic/claude-fable-5.2',
    'openrouter/anthropic/claude-opus-4-5',
  ],
  codex: ['openai/gpt-5.3-codex', 'openai/gpt-5.5', 'openrouter/openai/gpt-5.5'],
  opencode: [
    'opencode/claude-sonnet-4-6',
    'opencode/gpt-5.5',
    'anthropic/claude-sonnet-4-5',
    'openrouter/openai/gpt-5.5',
  ],
  cursor: ['cursor/composer-2.5', 'cursor/default', 'cursor/gpt-5.5'],
  antigravity: ['google/gemini-4-neon', 'google/gemini-4-carbon', 'google/gemini-3.8-flash'],
}

export function stateClass(state: string): string {
  switch (state) {
    case 'running':
      return 'badge badge-running'
    case 'idle':
    case 'creating':
      return 'badge badge-neutral'
    case 'paused':
      return 'badge badge-stopped'
    case 'error':
      return 'badge badge-failed'
    case 'deleted':
      return 'badge badge-missing'
    default:
      return 'badge badge-neutral'
  }
}

// snapshotStatusClass maps snapshot statuses onto the existing badge palette.
export function snapshotStatusClass(status: string): string {
  switch (status) {
    case 'ready':
      return 'badge badge-succeeded'
    case 'creating':
      return 'badge badge-neutral'
    case 'error':
      return 'badge badge-failed'
    case 'deleted':
      return 'badge badge-missing'
    default:
      return 'badge badge-neutral'
  }
}

// runStatusClass maps Upstash run statuses onto the existing badge palette.
export function runStatusClass(status: string): string {
  switch (status) {
    case 'completed':
      return 'badge badge-succeeded'
    case 'running':
      return 'badge badge-running'
    case 'failed':
    case 'cancelled':
      return 'badge badge-failed'
    default:
      return 'badge badge-neutral'
  }
}

export function opStatusClass(status: string): string {
  switch (status) {
    case 'success':
      return 'badge badge-succeeded'
    case 'error':
      return 'badge badge-failed'
    default:
      return 'badge badge-neutral'
  }
}

export function formatTime(value: string): string {
  if (!value) return '—'
  const d = new Date(value)
  return Number.isNaN(d.getTime()) ? value : d.toLocaleString()
}

// formatUnix renders an Upstash Unix-seconds timestamp for display.
export function formatUnix(sec: number): string {
  if (!sec) return '—'
  const d = new Date(sec * 1000)
  return Number.isNaN(d.getTime()) ? String(sec) : d.toLocaleString()
}
