import type { ComponentProps } from 'react'

export const ROW_LAYOUT =
  'flex min-h-row cursor-default items-center gap-[0.35rem] rounded-sm px-[0.4rem] py-[0.1rem] text-sm font-semibold text-fg/78'

interface RowProps extends ComponentProps<'div'> {
  interactive?: boolean // Lights on hover and when selected.
}

// What a project, a profile and a file all are in the sidebar: one line of the same size, spacing and ink.
export function Row({ interactive = false, className = '', ...props }: RowProps) {
  const lit = interactive ? 'hover:bg-fg/6 hover:text-fg aria-selected:bg-fg/10 aria-selected:text-fg' : ''
  return <div className={`${ROW_LAYOUT} ${lit} ${className}`} {...props} />
}
