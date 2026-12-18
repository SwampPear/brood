import { type CSSProperties, type DragEvent, type ReactNode, useEffect, useRef, useState } from 'react'

export const KIND_MIME_TYPE = 'application/x-brood-canvas-kind'

export interface CanvasKind {
  kind: string
  name: string
  preview: ReactNode
}

// A row that opens a menu of its own, such as Trigger holding each kind of trigger.
export interface CanvasGroup {
  name: string
  preview: ReactNode
  entries: CanvasMenuEntry[]
}

export type CanvasMenuEntry = CanvasKind | CanvasGroup

interface CanvasMenuProps {
  label: string // The button's, such as Add Shape.
  listLabel: string
  kinds: CanvasMenuEntry[]
  onInsert: (kind: string) => void
}

interface MenuListProps {
  label: string
  entries: CanvasMenuEntry[]
  style?: CSSProperties
  onInsert: (kind: string) => void
  onClose: () => void
}

const isGroup = (entry: CanvasMenuEntry): entry is CanvasGroup => 'entries' in entry

function startDragging(event: DragEvent, kind: string) {
  event.dataTransfer.setData(KIND_MIME_TYPE, kind)
  event.dataTransfer.effectAllowed = 'copy'
}

// One level of the menu. A group's menu opens beside its row, placed on the screen so a list that scrolls does not clip it.
function MenuList({ label, entries, style, onInsert, onClose }: MenuListProps) {
  const [openGroup, setOpenGroup] = useState<{ name: string; style: CSSProperties } | null>(null)

  function open(name: string, row: HTMLElement) {
    const bounds = row.getBoundingClientRect()
    setOpenGroup({ name, style: { position: 'fixed', top: bounds.top - 4, left: bounds.right + 4 } })
  }

  return (
    <div className="canvas-menu-list" role="menu" aria-label={label} style={style}>
      {entries.map((entry) =>
        isGroup(entry) ? (
          <div key={entry.name} onMouseEnter={(event) => open(entry.name, event.currentTarget.firstElementChild as HTMLElement)}>
            <button
              type="button"
              role="menuitem"
              className="canvas-menu-item canvas-menu-group"
              aria-haspopup="menu"
              aria-expanded={openGroup?.name === entry.name}
              onClick={(event) => (openGroup?.name === entry.name ? setOpenGroup(null) : open(entry.name, event.currentTarget))}
              onKeyDown={(event) => event.key === 'ArrowRight' && open(entry.name, event.currentTarget)}
            >
              {entry.preview}
              {entry.name}
              <svg
                className="canvas-menu-chevron"
                width={10}
                height={10}
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                strokeWidth={2}
                aria-hidden="true"
              >
                <path d="m9 6 6 6-6 6" />
              </svg>
            </button>
            {openGroup?.name === entry.name && (
              <MenuList label={entry.name} entries={entry.entries} style={openGroup.style} onInsert={onInsert} onClose={onClose} />
            )}
          </div>
        ) : (
          <button
            key={entry.kind}
            type="button"
            role="menuitem"
            className="canvas-menu-item"
            draggable
            onMouseEnter={() => setOpenGroup(null)}
            onDragStart={(event) => startDragging(event, entry.kind)}
            onDragEnd={onClose}
            onClick={() => {
              onInsert(entry.kind)
              onClose()
            }}
          >
            {entry.preview}
            {entry.name}
          </button>
        ),
      )}
    </div>
  )
}

// A floating button whose menu holds what can be added, in groups that open beside it: pick one to add it, or drag it to where it goes.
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
      {isOpen && <MenuList label={listLabel} entries={kinds} onInsert={onInsert} onClose={() => setIsOpen(false)} />}
    </div>
  )
}
