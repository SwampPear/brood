import { cx } from '@/utils/core/Cx'

export const ROW_LAYOUT = 'flex min-h-row cursor-default items-center gap-[0.35rem] rounded-sm px-[0.4rem] py-[0.1rem] font-semibold text-ink/78'

export const ROW = cx(ROW_LAYOUT, 'hover:bg-ink/6 hover:text-ink')

export const SELECTABLE_ROW = cx(ROW, 'aria-selected:bg-ink/10 aria-selected:text-ink aria-checked:bg-ink/10 aria-checked:text-ink')
