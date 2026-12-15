import { type CSSProperties, useState } from 'react'

interface ShapeTextProps {
  label: string
  text: string
  className: string
  style?: CSSProperties
  onDone: (text: string) => void
}

// The text of a shape or line while it is edited. Escape or leaving it ends the edit and keeps what was typed.
export function ShapeText({ label, text, className, style, onDone }: ShapeTextProps) {
  const [typed, setTyped] = useState(text)

  return (
    <textarea
      className={`nodrag nopan nowheel ${className}`}
      style={style}
      aria-label={label}
      value={typed}
      autoFocus
      onFocus={(event) => event.currentTarget.setSelectionRange(typed.length, typed.length)}
      onChange={(event) => setTyped(event.target.value)}
      onBlur={() => onDone(typed)}
      onKeyDown={(event) => {
        if (event.key === 'Escape') event.currentTarget.blur()
      }}
    />
  )
}
