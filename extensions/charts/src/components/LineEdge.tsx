import { type EdgeProps, EdgeLabelRenderer, getBezierPath, getSmoothStepPath, getStraightPath } from '@xyflow/react'
import { Arrow } from '@canvas/Arrow'
import { useCanvasActions } from '@canvas/CanvasActions'
import { CanvasText } from '@canvas/CanvasText'
import type { LineFlowEdge } from '@/utils/Flow'
import { colorOf, DASHES, DEFAULT_TEXT_SIZE } from './Paint'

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
  const actions = useCanvasActions()
  if (!data) return null
  const { line } = data
  const [path, labelX, labelY] = pathOf(props)
  const isEditing = actions.editing?.id === id
  const textStyle = { fontSize: line.style.textSize ?? DEFAULT_TEXT_SIZE }

  return (
    <>
      <Arrow
        path={path}
        selected={selected}
        stroke={line.style.stroke && colorOf(line.style.stroke)}
        dashes={line.style.dashed ? DASHES : undefined}
        start={line.arrows === 'both'}
        end={line.arrows !== 'none'}
      />
      {(isEditing || line.text !== '') && (
        <EdgeLabelRenderer>
          <div
            className="nodrag nopan line-label"
            style={{ transform: `translate(-50%, -50%) translate(${labelX}px, ${labelY}px)`, ...textStyle }}
            onDoubleClick={() => actions.startEditing({ id })}
          >
            {isEditing ? (
              <CanvasText
                label="Line text"
                className="line-text-editing"
                style={textStyle}
                text={line.text}
                onDone={(text) => actions.setText(id, text)}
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
