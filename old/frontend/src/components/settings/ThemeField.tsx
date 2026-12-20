import { Icon } from '@/components/icon/Icon'
import { THEMES } from '@/utils/profile/Themes'
import { ThemePreview } from './ThemePreview'

interface ThemeFieldProps {
  value: string
  onChange: (themeId: string) => void
}

export function ThemeField({ value, onChange }: ThemeFieldProps) {
  return (
    <div role="radiogroup" aria-label="Theme" className="flex flex-col gap-px">
      {THEMES.map((theme) => (
        <button
          key={theme.id}
          type="button"
          role="radio"
          aria-checked={value === theme.id}
          onClick={() => onChange(theme.id)}
          className="flex w-full cursor-pointer items-center gap-2 rounded-sm px-2 py-pad text-left text-sm text-fg hover:bg-fg/6 aria-checked:bg-fg/6"
        >
          <ThemePreview theme={theme} />
          {theme.name}
          {value === theme.id && <Icon name="check" size={14} className="ml-auto text-fg-faint" />}
        </button>
      ))}
    </div>
  )
}
