import { type EdgeProps, getSmoothStepPath, Position } from '@xyflow/react'
import { Arrow } from '@/canvas/Arrow'

// Half a handle's width, in canvas.css: a line starts and ends at the handle's outer edge, which stands this far out from the node.
const HANDLE_REACH = 4

const INWARD: Record<Position, [number, number]> = {
  [Position.Left]: [HANDLE_REACH, 0],
  [Position.Right]: [-HANDLE_REACH, 0],
  [Position.Top]: [0, HANDLE_REACH],
  [Position.Bottom]: [0, -HANDLE_REACH],
}

// The line from a node to the one that comes after it, touching both.
export function LinkEdge(props: EdgeProps) {
  const [sourceX, sourceY] = [props.sourceX + INWARD[props.sourcePosition][0], props.sourceY + INWARD[props.sourcePosition][1]]
  const [targetX, targetY] = [props.targetX + INWARD[props.targetPosition][0], props.targetY + INWARD[props.targetPosition][1]]
  const [path] = getSmoothStepPath({ ...props, sourceX, sourceY, targetX, targetY, borderRadius: 4 })
  return <Arrow path={path} selected={props.selected} />
}
