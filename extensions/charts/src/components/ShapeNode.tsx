import { NodeResizer, type NodeProps, useKeyPress } from '@xyflow/react'
import type { CSSProperties } from 'react'
import { useCanvasActions } from '@canvas/CanvasActions'
import { CanvasText } from '@canvas/CanvasText'
import { Handles } from '@canvas/Handles'
import { GRID, type Side } from '@canvas/Model'
import type { ShapeKind } from '@/types/Chart'
import { cx } from '@/utils/Cx'
import type { ShapeFlowNode } from '@/utils/Flow'
import { DEFAULT_TEXT_SIZE, fillOf, strokeOf } from './Paint'
import { ShapeOutline } from './ShapeOutline'

const BOX_KINDS: ShapeKind[] = ['process', 'terminator', 'text', 'note']
const SIDES: Side[] = ['top', 'right', 'bottom', 'left']

// A shape on the canvas: the automation builder's card for the box-like kinds, an SVG outline for the others, with a handle on each side to draw a line from.
export function ShapeNode({ id, data, selected }: NodeProps<ShapeFlowNode>) {
  const { shape } = data
  const actions = useCanvasActions()
  const keepsRatio = useKeyPress('Shift')
  const isBox = BOX_KINDS.includes(shape.kind)
  const fill = fillOf(shape.kind, shape.style)
  // A shape selected alone shows its resize frame; one selected with others has none, so its edge takes the accent instead, and nothing rings it.
  const isSelectedWithOthers = selected && actions.onlySelectedBox !== id
  const stroke = isSelectedWithOthers ? 'var(--color-accent)' : strokeOf(shape.kind, shape.style)
  const textStyle: CSSProperties = { fontSize: shape.style.textSize ?? DEFAULT_TEXT_SIZE }
  const boxStyle: CSSProperties = isBox ? { background: fill, borderColor: stroke, borderStyle: shape.style.dashed ? 'dashed' : 'solid' } : {}
  const isEditing = actions.editing?.id === id

  return (
    <div
      className={cx('shape', `shape-${shape.kind}`, !isBox && 'shape-outlined')}
      style={boxStyle}
      role="group"
      aria-label={`${shape.text.trim() || shape.kind} shape`}
      aria-selected={selected}
      onDoubleClick={() => actions.startEditing({ id })}
    >
      <NodeResizer
        isVisible={actions.onlySelectedBox === id}
        keepAspectRatio={keepsRatio}
        minWidth={2 * GRID}
        minHeight={2 * GRID}
        color="var(--color-accent)"
        onResizeStart={actions.startGesture}
        onResizeEnd={actions.finishGesture}
      />
      {!isBox && (
        <ShapeOutline
          className="shape-outline"
          kind={shape.kind}
          width={shape.width}
          height={shape.height}
          fill={fill}
          stroke={stroke}
          dashed={shape.style.dashed}
        />
      )}
      {isEditing ? (
        <CanvasText
          label="Shape text"
          className="shape-label shape-label-editing"
          style={textStyle}
          text={actions.editing?.startWith ?? shape.text}
          onDone={(text) => actions.setText(id, text)}
        />
      ) : (
        <div className="shape-label" style={textStyle}>
          {shape.text}
        </div>
      )}
      <Handles sides={SIDES} />
    </div>
  )
}
