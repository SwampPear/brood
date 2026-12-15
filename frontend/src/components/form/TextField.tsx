import type { ReactNode } from 'react'
import { FIELD } from './Field'

interface TextFieldProps {
  value: string
  onChange: (value: string) => void
  placeholder: string
  label?: string
  autoFocus?: boolean
  secret?: boolean // Not shown as it is typed, nor offered to be remembered.
  mono?: boolean // Set in a monospaced face, for a value read the way a shell shows it.
  optional?: boolean // Whether it may be left empty.
  action?: ReactNode // Beside the field, as a button that fills it.
}

export function TextField({
  value,
  onChange,
  placeholder,
  label = 'Name',
  autoFocus = true,
  secret = false,
  mono = false,
  optional = false,
  action,
}: TextFieldProps) {
  return (
    <label className={FIELD}>
      {label}
      <span className="flex items-center gap-2">
        <input
          className={`min-w-0 flex-1 rounded-sm bg-fg/6 px-pad py-[0.25rem] font-medium text-fg outline-none placeholder:text-fg/30 focus:bg-fg/9 ${mono ? 'font-mono text-[0.72rem]' : ''}`}
          type={secret ? 'password' : 'text'}
          autoComplete={secret ? 'new-password' : undefined}
          spellCheck={mono ? false : undefined}
          aria-label={label}
          value={value}
          onChange={(event) => onChange(event.target.value)}
          placeholder={placeholder}
          required={!optional}
          autoFocus={autoFocus}
        />
        {action}
      </span>
    </label>
  )
}
