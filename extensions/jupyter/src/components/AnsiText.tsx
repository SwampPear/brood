import type { CSSProperties } from 'react'
import { ansiSegmentsOf, type AnsiStyle } from '@/utils/Ansi'
import { cx } from '@/utils/Cx'

const cssOf = (style: AnsiStyle): CSSProperties => ({
  color: style.color,
  backgroundColor: style.background,
  fontWeight: style.bold ? 600 : undefined,
  fontStyle: style.italic ? 'italic' : undefined,
  textDecoration: style.underline ? 'underline' : undefined,
})

export function AnsiText({ text, failed = false }: { text: string; failed?: boolean }) {
  return (
    <pre className={cx('output-text', failed && 'output-failed')}>
      {ansiSegmentsOf(text).map((segment, index) => (
        <span key={index} style={cssOf(segment.style)}>
          {segment.text}
        </span>
      ))}
    </pre>
  )
}
