import type { TerminalState } from '@/types/Terminal'
import { cx } from '@/utils/core/Cx'

const DOT_COLORS: Record<TerminalState, string> = {
  waiting: 'bg-danger',
  working: 'bg-opal-gold',
  idle: 'bg-opal-mint',
}

export function StatusDot({ state, label }: { state: TerminalState; label: string }) {
  return <span className={cx('size-1.5 shrink-0 rounded-full', DOT_COLORS[state])} role="img" aria-label={label} title={label} />
}
