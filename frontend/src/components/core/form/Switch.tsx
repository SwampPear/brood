interface SwitchProps {
  label: string
  labelHidden?: boolean
  checked: boolean
  onChange: (checked: boolean) => void
  disabled?: boolean
}

export function Switch({ label, labelHidden = false, checked, onChange, disabled = false }: SwitchProps) {
  return (
    <button
      type="button"
      role="switch"
      aria-checked={checked}
      disabled={disabled}
      onClick={() => onChange(!checked)}
      className="group flex w-fit cursor-pointer items-center gap-2 leading-none focus-visible:outline-none disabled:cursor-default disabled:opacity-50"
    >
      <span className={labelHidden ? 'sr-only' : undefined}>{label}</span>
      <span
        aria-hidden
        className="relative h-4 w-7 shrink-0 rounded-full bg-ink/12 transition-colors duration-200 ease-snap group-hover:bg-ink/18 group-focus-visible:ring-2 group-focus-visible:ring-accent/50 group-aria-checked:bg-accent group-aria-checked:group-hover:bg-accent/85 motion-reduce:transition-none"
      >
        <span className="absolute top-0.5 left-0.5 size-3 rounded-full bg-raised shadow-[0_1px_2px_rgb(43_36_25/0.25)] transition-transform duration-200 ease-snap group-aria-checked:translate-x-3 motion-reduce:transition-none" />
      </span>
    </button>
  )
}
