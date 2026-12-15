import type { ReactNode } from 'react'

interface TextFieldProps {
  value: string
  onChange: (value: string) => void
  placeholder: string
  label?: string
  autoFocus?: boolean
  mono?: boolean // Set in a monospaced face, for a value read the way a shell shows it.
  action?: ReactNode // Beside the field, as a button that fills it.
}

export function TextField({ value, onChange, placeholder, label = 'Name', autoFocus = true, mono = false, action }: TextFieldProps) {
  return (
    <label className="flex flex-col gap-[0.3rem] text-fg-faint">
      {label}
      <span className="flex items-center gap-2">
        <input
          className={`min-w-0 flex-1 rounded-sm bg-fg/6 px-[0.4rem] py-[0.25rem] font-medium text-fg outline-none placeholder:text-fg/30 focus:bg-fg/9 ${mono ? 'font-mono text-[0.72rem]' : ''}`}
          spellCheck={mono ? false : undefined}
          aria-label={label}
          value={value}
          onChange={(event) => onChange(event.target.value)}
          placeholder={placeholder}
          required
          autoFocus={autoFocus}
        />
        {action}
      </span>
    </label>
  )
}
