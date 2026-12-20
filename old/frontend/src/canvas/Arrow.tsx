import { BaseEdge } from '@xyflow/react'
import { useId } from 'react'

interface ArrowProps {
  path: string
  selected?: boolean
  stroke?: string
  dashes?: string
  start?: boolean // Whether it has a head at this end.
  end?: boolean
}

// A line between two boxes with its arrowheads, in the accent while it is selected.
export function Arrow({ path, selected, stroke = 'var(--color-fg-faint)', dashes, start = false, end = true }: ArrowProps) {
  const head = `canvas-arrowhead-${useId().replace(/\W/g, '')}`
  const color = selected ? 'var(--color-accent)' : stroke
  return (
    <>
      <defs>
        <marker id={head} viewBox="0 0 10 10" refX="10" refY="5" markerWidth="6" markerHeight="6" orient="auto-start-reverse">
          <path d="M0,0 L10,5 L0,10 Z" style={{ fill: color }} />
        </marker>
      </defs>
      <BaseEdge
        path={path}
        style={{ stroke: color, strokeWidth: 1.5, strokeDasharray: dashes }}
        markerEnd={end ? `url(#${head})` : undefined}
        markerStart={start ? `url(#${head})` : undefined}
      />
    </>
  )
}
