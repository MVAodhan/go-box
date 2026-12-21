// Shared presentational helpers and option lists for the sandbox UI
// components.

// Resource options mirror the Sprites config limits (1-16 vCPU, up to 32 GiB
// RAM, up to 1024 GiB disk).
export const CPU_OPTIONS = [1, 2, 4, 8, 16]
export const RAM_OPTIONS = [1, 2, 4, 8, 16, 32]
export const DISK_OPTIONS = [20, 50, 100, 200, 500, 1000]

// Sprite states reported by the Sprites API.
export const STATES = ['running', 'warm', 'suspended', 'cold', 'error', 'deleting']

export function stateClass(state: string): string {
  switch (state) {
    case 'running':
      return 'badge badge-running'
    case 'warm':
    case 'suspended':
    case 'cold':
      return 'badge badge-stopped'
    case 'error':
      return 'badge badge-failed'
    case 'deleting':
      return 'badge badge-missing'
    default:
      return 'badge badge-neutral'
  }
}

export function formatTime(value: string): string {
  if (!value) return '—'
  const d = new Date(value)
  return Number.isNaN(d.getTime()) ? value : d.toLocaleString()
}
