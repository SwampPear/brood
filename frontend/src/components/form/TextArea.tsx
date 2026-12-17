import type { ReactNode } from 'react'

interface TextAreaProps {
  value: string
  onChange: (value: string) => void
  placeholder: string
  label: string
  tall?: boolean // For a text that is the point of its page.
  mono?: boolean // Set in a monospaced face, for a file shown as it is.
  footer?: ReactNode // Controls drawn inside the field, under the text.
}

// A field that grows with its text.
export function TextArea({ value, onChange, placeholder, label, tall = false, mono = false, footer }: TextAreaProps) {
  return (
    <div className="flex flex-col rounded-sm bg-fg/6 focus-within:bg-fg/9">
      <textarea
        className={`resize-none field-sizing-content bg-transparent px-pad py-[0.25rem] text-fg outline-none placeholder:text-fg/30 ${tall ? 'min-h-40' : 'min-h-16'} ${mono ? 'font-mono text-[0.72rem]' : ''}`}
        spellCheck={mono ? false : undefined}
        aria-label={label}
        value={value}
        onChange={(event) => onChange(event.target.value)}
        placeholder={placeholder}
      />
      {footer && <div className="flex items-center gap-2 p-pad">{footer}</div>}
    </div>
  )
}
