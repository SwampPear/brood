import { Handle, Position } from '@xyflow/react'
import type { Side } from './Model'

const POSITIONS: Record<Side, Position> = { top: Position.Top, right: Position.Right, bottom: Position.Bottom, left: Position.Left }

// A handle on each of these sides of a box to draw a line from.
export function Handles({ sides }: { sides: Side[] }) {
  return sides.map((side) => <Handle key={side} id={side} type="source" position={POSITIONS[side]} aria-label={`Draw a line from the ${side}`} />)
}
