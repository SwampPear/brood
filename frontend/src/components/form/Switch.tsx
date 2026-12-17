interface SwitchProps {
  label: string
  checked: boolean
  onChange: (checked: boolean) => void
  disabled?: boolean
  title?: string // Shown on hover, to say what it switches.
}

export function Switch({ label, checked, onChange, disabled = false, title }: SwitchProps) {
  return (
    <button
      type="button"
      role="switch"
      aria-checked={checked}
      title={title}
      disabled={disabled}
      onClick={() => onChange(!checked)}
      className="group flex w-fit cursor-pointer items-center gap-2 leading-none text-fg-faint disabled:cursor-default disabled:opacity-50"
    >
      {label}
      <span
        aria-hidden
        className="relative h-4 w-7 shrink-0 rounded-full bg-fg/12 transition-colors duration-200 ease-snap group-hover:bg-fg/18 group-focus-visible:ring-2 group-focus-visible:ring-accent/50 group-aria-checked:bg-accent group-aria-checked:group-hover:bg-accent/85 motion-reduce:transition-none"
      >
        <span className="absolute top-0.5 left-0.5 size-3 rounded-full bg-surface-raised shadow-sm transition-transform duration-200 ease-snap group-aria-checked:translate-x-3 motion-reduce:transition-none" />
      </span>
    </button>
  )
}
