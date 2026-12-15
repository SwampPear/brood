import { type CSSProperties, useState } from 'react'

interface CanvasTextProps {
  label: string
  text: string
  className: string
  style?: CSSProperties
  oneLine?: boolean
  onDone: (text: string) => void
}

// The text of a box or link while it is edited. Escape or leaving it, and Enter when it is one line, ends the edit and keeps what was typed.
export function CanvasText({ label, text, className, style, oneLine = false, onDone }: CanvasTextProps) {
  const [typed, setTyped] = useState(text)

  return (
    <textarea
      className={`nodrag nopan nowheel ${className}`}
      style={style}
      rows={oneLine ? 1 : undefined}
      aria-label={label}
      value={typed}
      autoFocus
      onFocus={(event) => event.currentTarget.setSelectionRange(typed.length, typed.length)}
      onChange={(event) => setTyped(event.target.value)}
      onBlur={() => onDone(typed)}
      onKeyDown={(event) => {
        if (event.key === 'Escape' || (oneLine && event.key === 'Enter')) event.currentTarget.blur()
      }}
    />
  )
}
