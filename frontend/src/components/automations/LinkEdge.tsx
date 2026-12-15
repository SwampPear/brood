import { type EdgeProps, getSmoothStepPath } from '@xyflow/react'
import { Arrow } from '@/canvas/Arrow'

// The line from a node to the one that comes after it.
export function LinkEdge(props: EdgeProps) {
  const [path] = getSmoothStepPath({ ...props, borderRadius: 4 })
  return <Arrow path={path} selected={props.selected} />
}
