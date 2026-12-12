import { cx } from '@/utils/core/Cx'

interface ColorFieldProps {
  label: string
  value: string
  colors: string[]
  onChange: (color: string) => void
}

export function ColorField({ label, value, colors, onChange }: ColorFieldProps) {
  return (
    <div role="radiogroup" aria-label={label} className="flex gap-[0.4rem]">
      {colors.map((color) => {
        const chosen = color.toLowerCase() === value.toLowerCase()
        return (
          <button
            key={color}
            type="button"
            role="radio"
            aria-checked={chosen}
            aria-label={color}
            onClick={() => !chosen && onChange(color)}
            className={cx(
              'size-5 cursor-pointer rounded-full ring-offset-2 ring-offset-raised',
              chosen ? 'ring-2 ring-ink/60' : 'hover:ring-2 hover:ring-ink/20',
            )}
            style={{ background: color }}
          />
        )
      })}
    </div>
  )
}
