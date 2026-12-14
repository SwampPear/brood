import { type DragEvent, useEffect, useRef, useState } from 'react'
import type { ShapeKind } from '@/types/Chart'
import { Icon } from './Icon'
import { fillOf, strokeOf } from './Paint'
import { ShapeOutline } from './ShapeOutline'

export const SHAPE_MIME_TYPE = 'application/x-brood-chart-shape'

const SHAPES: { kind: ShapeKind; name: string }[] = [
  { kind: 'process', name: 'Process' },
  { kind: 'terminator', name: 'Terminator' },
  { kind: 'decision', name: 'Decision' },
  { kind: 'data', name: 'Data' },
  { kind: 'database', name: 'Database' },
  { kind: 'document', name: 'Document' },
  { kind: 'text', name: 'Text' },
  { kind: 'note', name: 'Note' },
]

const PREVIEW_WIDTH = 36
const PREVIEW_HEIGHT = 24

// A floating button whose menu holds the shapes: pick one to drop it in the middle of the view, or drag it to where it goes.
export function ShapeLibrary({ onInsert }: { onInsert: (kind: ShapeKind) => void }) {
  const [isOpen, setIsOpen] = useState(false)
  const menu = useRef<HTMLDivElement>(null)

  useEffect(() => {
    if (!isOpen) return
    const closeOutside = (event: PointerEvent) => !menu.current?.contains(event.target as Node) && setIsOpen(false)
    const closeOnEscape = (event: KeyboardEvent) => event.key === 'Escape' && setIsOpen(false)
    document.addEventListener('pointerdown', closeOutside)
    document.addEventListener('keydown', closeOnEscape)
    return () => {
      document.removeEventListener('pointerdown', closeOutside)
      document.removeEventListener('keydown', closeOnEscape)
    }
  }, [isOpen])

  function startDragging(event: DragEvent, kind: ShapeKind) {
    event.dataTransfer.setData(SHAPE_MIME_TYPE, kind)
    event.dataTransfer.effectAllowed = 'copy'
  }

  function insert(kind: ShapeKind) {
    onInsert(kind)
    setIsOpen(false)
  }

  return (
    <div className="shape-menu" ref={menu}>
      <button
        type="button"
        className="shape-menu-button"
        aria-label="Add Shape"
        aria-haspopup="menu"
        aria-expanded={isOpen}
        data-state={isOpen ? 'open' : 'closed'}
        onClick={() => setIsOpen((open) => !open)}
      >
        <Icon name="plus" size={14} />
      </button>
      {isOpen && (
        <div className="shape-menu-list" role="menu" aria-label="Shapes">
          {SHAPES.map(({ kind, name }) => (
            <button
              key={kind}
              type="button"
              role="menuitem"
              className="shape-menu-item"
              draggable
              onDragStart={(event) => startDragging(event, kind)}
              onDragEnd={() => setIsOpen(false)}
              onClick={() => insert(kind)}
            >
              <ShapeOutline
                kind={kind}
                width={PREVIEW_WIDTH}
                height={PREVIEW_HEIGHT}
                fill={fillOf(kind, {})}
                stroke={kind === 'text' ? 'color-mix(in srgb, var(--color-ink) 30%, transparent)' : strokeOf(kind, {})}
                dashed={kind === 'text'}
              />
              {name}
            </button>
          ))}
        </div>
      )}
    </div>
  )
}
