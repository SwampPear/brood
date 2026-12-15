interface ColorFieldProps {
  label: string
  value: string
  colors: readonly string[]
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
            onClick={() => onChange(color)}
            className={`size-5 cursor-pointer rounded-full ring-offset-2 ring-offset-surface-raised ${chosen ? 'ring-2 ring-fg/60' : 'hover:ring-2 hover:ring-fg/20'}`}
            style={{ background: color }}
          />
        )
      })}
    </div>
  )
}
