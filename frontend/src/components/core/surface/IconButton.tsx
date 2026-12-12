import type { MouseEvent } from 'react'
import { Icon, type IconName } from '@/components/core/icon/Icon'
import { cx } from '@/utils/core/Cx'

export const ICON_BUTTON = 'grid size-5 shrink-0 cursor-default place-items-center rounded-sm text-ink/30 hover:bg-ink/6 hover:text-ink/60'

export const ICON_BUTTON_ANCHOR = `${ICON_BUTTON} data-[state=open]:bg-ink/6 data-[state=open]:text-ink/60`

interface IconButtonProps {
  icon: IconName
  iconSize?: number
  label: string
  title?: string
  pressed?: boolean
  disabled?: boolean
  className?: string
  onClick: (event: MouseEvent<HTMLButtonElement>) => void
}

export function IconButton({ icon, iconSize = 12, label, title, pressed, disabled, className, onClick }: IconButtonProps) {
  return (
    <button
      type="button"
      className={cx(ICON_BUTTON, className)}
      aria-label={label}
      title={title}
      aria-pressed={pressed}
      disabled={disabled}
      onClick={onClick}
    >
      <Icon name={icon} size={iconSize} />
    </button>
  )
}
