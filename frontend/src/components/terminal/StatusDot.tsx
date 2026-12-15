import type { ShellState } from '@/types/Terminal'

const COLORS: Record<ShellState, string> = {
  waiting: 'bg-danger',
  working: 'bg-amber-400',
  idle: 'bg-emerald-400',
}

export function StatusDot({ state }: { state: ShellState }) {
  return <span className={`size-1.5 shrink-0 rounded-full ${COLORS[state]}`} role="img" aria-label={state} title={state} />
}
