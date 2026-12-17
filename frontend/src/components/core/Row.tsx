import type { ComponentProps } from 'react'

export const ROW_LAYOUT = 'flex min-h-row cursor-default items-center gap-tight rounded-sm px-pad py-[0.1rem] text-sm font-semibold text-fg/78'

export const ROW_INTERACTIVE = 'hover:bg-fg/6 hover:text-fg aria-selected:bg-fg/10 aria-selected:text-fg'

interface RowProps extends ComponentProps<'div'> {
  interactive?: boolean // Lights on hover and when selected.
}

// What a project, a profile and a file all are in the sidebar: one line of the same size, spacing and ink.
export function Row({ interactive = false, className = '', ...props }: RowProps) {
  return <div className={`${ROW_LAYOUT} ${interactive ? ROW_INTERACTIVE : ''} ${className}`} {...props} />
}
