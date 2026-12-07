import { PANEL } from '@/components/core/Panel'
import { cx } from '@/utils/Cx'

export function TopBar() {
  return <header className={cx(PANEL, 'h-[calc(var(--spacing-row)+2*var(--spacing-inset))] shrink-0')} />
}
