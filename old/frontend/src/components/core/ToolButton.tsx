import { ICON_BUTTON } from '@/components/core/IconButton'
import { Icon, type IconName } from '@/components/icon/Icon'

interface ToolButtonProps {
  icon: IconName
  label: string
  onClick: () => void
  disabled?: boolean
  pressed?: boolean
}

// One of the actions at the head of a page.
export function ToolButton({ icon, label, onClick, disabled, pressed }: ToolButtonProps) {
  return (
    <button
      type="button"
      className={`${ICON_BUTTON} disabled:opacity-40 aria-pressed:bg-fg/6 aria-pressed:text-fg`}
      aria-label={label}
      title={label}
      aria-pressed={pressed}
      disabled={disabled}
      onClick={onClick}
    >
      <Icon name={icon} size={14} />
    </button>
  )
}
