import type { ReactNode } from 'react'
import { cx } from '@/utils/core/Cx'

export function Group({ legend, danger = false, children }: { legend: string; danger?: boolean; children: ReactNode }) {
  return (
    <fieldset
      className={cx(
        'm-0 flex flex-col items-start gap-[0.6rem] rounded-sm border px-[0.8rem] pt-[0.5rem] pb-[0.8rem]',
        danger ? 'border-danger/35 bg-danger/5' : 'border-ink/10',
      )}
    >
      <legend className={cx('px-1 font-semibold', danger ? 'text-danger' : 'text-ink-faint')}>{legend}</legend>
      {children}
    </fieldset>
  )
}
