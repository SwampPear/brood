import type { ShapeKind } from '@/types/Chart'
import { DASHES } from './Paint'

interface ShapeOutlineProps {
  kind: ShapeKind
  width: number
  height: number
  fill: string
  stroke: string
  dashed?: boolean
  className?: string
}

// Half the stroke, so the outline is drawn inside the shape's box instead of clipped at its edge.
const INSET = 0.5

function rounded(width: number, height: number, radius: number) {
  return <rect x={INSET} y={INSET} width={width - 2 * INSET} height={height - 2 * INSET} rx={radius} />
}

function outlineOf(kind: ShapeKind, width: number, height: number) {
  const right = width - INSET
  const bottom = height - INSET
  if (kind === 'process') return rounded(width, height, 6)
  if (kind === 'terminator') return rounded(width, height, height / 2)
  if (kind === 'text' || kind === 'note') return rounded(width, height, 2)
  if (kind === 'decision') return <path d={`M${width / 2},${INSET} L${right},${height / 2} L${width / 2},${bottom} L${INSET},${height / 2} Z`} />
  if (kind === 'data') {
    const slant = Math.min(width * 0.15, height * 0.5)
    return <path d={`M${slant},${INSET} L${right},${INSET} L${width - slant},${bottom} L${INSET},${bottom} Z`} />
  }
  if (kind === 'database') {
    const radiusX = width / 2 - INSET
    const radiusY = Math.min(height * 0.12, 12)
    return (
      <>
        <path
          d={`M${INSET},${radiusY} L${INSET},${height - radiusY} A${radiusX},${radiusY} 0 0 0 ${right},${height - radiusY} L${right},${radiusY} A${radiusX},${radiusY} 0 0 0 ${INSET},${radiusY} Z`}
        />
        <ellipse cx={width / 2} cy={radiusY} rx={radiusX} ry={radiusY - INSET} />
      </>
    )
  }
  const wave = Math.min(height * 0.08, 8)
  return (
    <path
      d={`M${INSET},${INSET} L${right},${INSET} L${right},${height - wave} Q${width * 0.75},${height - 3 * wave} ${width / 2},${height - wave} Q${width * 0.25},${height + wave} ${INSET},${height - wave} Z`}
    />
  )
}

// The outline of a shape drawn in SVG, at the shape's own size so its stroke keeps one width.
export function ShapeOutline({ kind, width, height, fill, stroke, dashed = false, className }: ShapeOutlineProps) {
  return (
    <svg
      className={className}
      width={width}
      height={height}
      viewBox={`0 0 ${width} ${height}`}
      style={{ fill, stroke, strokeDasharray: dashed ? DASHES : undefined }}
      aria-hidden="true"
    >
      {outlineOf(kind, width, height)}
    </svg>
  )
}
