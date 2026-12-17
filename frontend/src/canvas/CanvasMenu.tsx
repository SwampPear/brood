import { type DragEvent, type ReactNode, useEffect, useRef, useState } from 'react'

export const KIND_MIME_TYPE = 'application/x-brood-canvas-kind'

export interface CanvasKind {
  kind: string
  name: string
  preview: ReactNode
}

interface CanvasMenuProps {
  label: string // The button's, such as Add Shape.
  listLabel: string
  kinds: CanvasKind[]
  onInsert: (kind: string) => void
}

// A floating button whose menu holds what can be added: pick one to add it, or drag it to where it goes.
export function CanvasMenu({ label, listLabel, kinds, onInsert }: CanvasMenuProps) {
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

  function startDragging(event: DragEvent, kind: string) {
    event.dataTransfer.setData(KIND_MIME_TYPE, kind)
    event.dataTransfer.effectAllowed = 'copy'
  }

  function insert(kind: string) {
    onInsert(kind)
    setIsOpen(false)
  }

  return (
    <div className="canvas-menu" ref={menu}>
      <button
        type="button"
        className="canvas-menu-button"
        aria-label={label}
        aria-haspopup="menu"
        aria-expanded={isOpen}
        data-state={isOpen ? 'open' : 'closed'}
        onClick={() => setIsOpen((open) => !open)}
      >
        <svg width={14} height={14} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth={1.75} strokeLinecap="round" aria-hidden="true">
          <path d="M12 5v14M5 12h14" />
        </svg>
      </button>
      {isOpen && (
        <div className="canvas-menu-list" role="menu" aria-label={listLabel}>
          {kinds.map(({ kind, name, preview }) => (
            <button
              key={kind}
              type="button"
              role="menuitem"
              className="canvas-menu-item"
              draggable
              onDragStart={(event) => startDragging(event, kind)}
              onDragEnd={() => setIsOpen(false)}
              onClick={() => insert(kind)}
            >
              {preview}
              {name}
            </button>
          ))}
        </div>
      )}
    </div>
  )
}
