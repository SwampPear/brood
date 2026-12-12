import type { CSSProperties } from 'react'
import { ansiSegmentsOf, type AnsiStyle } from '@/utils/notebook/Ansi'
import { cx } from '@/utils/core/Cx'

const cssOf = (style: AnsiStyle): CSSProperties => ({
  color: style.color,
  backgroundColor: style.background,
  fontWeight: style.bold ? 600 : undefined,
  fontStyle: style.italic ? 'italic' : undefined,
  textDecoration: style.underline ? 'underline' : undefined,
})

export function AnsiText({ text, className }: { text: string; className?: string }) {
  return (
    <pre className={cx('m-0 overflow-x-auto px-3 py-2 font-mono text-xs leading-5 whitespace-pre-wrap', className)}>
      {ansiSegmentsOf(text).map((segment, index) => (
        <span key={index} style={cssOf(segment.style)}>
          {segment.text}
        </span>
      ))}
    </pre>
  )
}
