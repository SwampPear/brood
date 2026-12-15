import type { CanvasKind } from '@canvas/CanvasMenu'
import type { ShapeKind } from '@/types/Chart'
import { fillOf, strokeOf } from './Paint'
import { ShapeOutline } from './ShapeOutline'

const NAMES: Record<ShapeKind, string> = {
  process: 'Process',
  terminator: 'Terminator',
  decision: 'Decision',
  data: 'Data',
  database: 'Database',
  document: 'Document',
  text: 'Text',
  note: 'Note',
}

const PREVIEW_WIDTH = 36
const PREVIEW_HEIGHT = 24

// The shapes the menu offers, each with its outline.
export const SHAPE_KINDS: CanvasKind[] = (Object.keys(NAMES) as ShapeKind[]).map((kind) => ({
  kind,
  name: NAMES[kind],
  preview: (
    <ShapeOutline
      kind={kind}
      width={PREVIEW_WIDTH}
      height={PREVIEW_HEIGHT}
      fill={fillOf(kind, {})}
      stroke={kind === 'text' ? 'color-mix(in srgb, var(--color-ink) 30%, transparent)' : strokeOf(kind, {})}
      dashed={kind === 'text'}
    />
  ),
}))
