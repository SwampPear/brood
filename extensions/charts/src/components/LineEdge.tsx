import { BaseEdge, type EdgeProps, EdgeLabelRenderer, getBezierPath, getSmoothStepPath, getStraightPath } from '@xyflow/react'
import type { LineFlowEdge } from '@/utils/Flow'
import { useChartActions } from './ChartActions'
import { colorOf, DASHES, DEFAULT_TEXT_SIZE } from './Paint'
import { ShapeText } from './ShapeText'

function pathOf(props: EdgeProps<LineFlowEdge>) {
  const { sourceX, sourceY, sourcePosition, targetX, targetY, targetPosition } = props
  const kind = props.data?.line.kind
  if (kind === 'straight') return getStraightPath({ sourceX, sourceY, targetX, targetY })
  if (kind === 'curved') return getBezierPath({ sourceX, sourceY, sourcePosition, targetX, targetY, targetPosition })
  return getSmoothStepPath({ sourceX, sourceY, sourcePosition, targetX, targetY, targetPosition, borderRadius: 4 })
}

// A line between two shapes: orthogonal, straight or curved, with its arrowheads, dashes and colour from its style, and its text at the middle.
export function LineEdge(props: EdgeProps<LineFlowEdge>) {
  const { id, data, selected } = props
  const actions = useChartActions()
  if (!data) return null
  const { line } = data
  const [path, labelX, labelY] = pathOf(props)
  const stroke = selected ? 'var(--color-accent)' : line.style.stroke ? colorOf(line.style.stroke) : 'var(--color-ink-faint)'
  const arrowhead = `chart-arrowhead-${id}`
  const isEditing = actions.editing?.id === id
  const textStyle = { fontSize: line.style.textSize ?? DEFAULT_TEXT_SIZE }

  return (
    <>
      <defs>
        <marker id={arrowhead} viewBox="0 0 10 10" refX="9" refY="5" markerWidth="8" markerHeight="8" orient="auto-start-reverse">
          <path d="M0,0 L10,5 L0,10 Z" style={{ fill: stroke }} />
        </marker>
      </defs>
      <BaseEdge
        path={path}
        style={{ stroke, strokeWidth: 1.5, strokeDasharray: line.style.dashed ? DASHES : undefined }}
        markerEnd={line.arrows === 'none' ? undefined : `url(#${arrowhead})`}
        markerStart={line.arrows === 'both' ? `url(#${arrowhead})` : undefined}
      />
      {(isEditing || line.text !== '') && (
        <EdgeLabelRenderer>
          <div
            className="nodrag nopan line-label"
            style={{ transform: `translate(-50%, -50%) translate(${labelX}px, ${labelY}px)`, ...textStyle }}
            onDoubleClick={() => actions.startEditing({ id })}
          >
            {isEditing ? (
              <ShapeText
                label="Line text"
                className="line-text-editing"
                style={textStyle}
                text={line.text}
                onDone={(text) => actions.setLineText(id, text)}
              />
            ) : (
              line.text
            )}
          </div>
        </EdgeLabelRenderer>
      )}
    </>
  )
}
