'use client'

import { useEffect, useRef, useState, type KeyboardEvent } from 'react'
import { ContextMenu } from '@/components/core/menu/ContextMenu'
import type { MenuAction, MenuSection } from '@/components/core/menu/Menu'
import { useTreeDrag } from '@/hooks/explorer/useTreeDrag'
import { PROJECT_ROOT, refKey, sameRef, type CreateKind, type DocPath, type DocRef, type DocRoot, type TreeRoot } from '@/types/Doc'
import type { Refusal } from '@/types/Refusal'
import { ancestorsOf, joinPath, parentOf, rebasePath } from '@/utils/Path'
import type { RootStatus } from '@/utils/TerminalStates'
import { flatten, folderKeys, type Row } from './Rows'
import { TreeRow, type TreeCommand } from './TreeRow'

export type { TreeCommand }

interface ExplorerProps {
  roots: TreeRoot[]
  current: DocRef | null
  onOpen: (ref: DocRef) => void
  onCreate: (kind: CreateKind, at: DocRef) => void
  onCommand: (command: TreeCommand, ref: DocRef) => void
  onCreateRepo: () => void
  rootStatuses: Partial<Record<DocRoot, RootStatus>>
  onMove: (root: DocRoot, from: DocPath, to: DocPath) => void
  isTaken: (root: DocRoot, path: DocPath) => boolean
  pendingRename: DocRef | null
  // The name typed into the pending row, or null if it was abandoned.
  onRename: (ref: DocRef, name: string | null) => Promise<Refusal>
}

const rebaseKeys = (keys: Set<string>, root: DocRoot, from: DocPath, to: DocPath) =>
  new Set([...keys].map((key) => (key.startsWith(`${root}:`) ? refKey({ root, path: rebasePath(key.slice(root.length + 1), from, to) }) : key)))

export function Explorer({
  roots,
  current,
  onOpen,
  onCreate,
  onCommand,
  onCreateRepo,
  rootStatuses,
  onMove,
  isTaken,
  pendingRename,
  onRename,
}: ExplorerProps) {
  const [expanded, setExpanded] = useState<Set<string>>(() => new Set())
  // Held by the row it sits on, so rows coming and going above it do not move it; the index is where it falls back to when its row goes away.
  const [cursor, setCursor] = useState({ key: '', index: 0 })
  const list = useRef<HTMLUListElement>(null)

  const rows = flatten(roots, expanded)
  const keyOf = (row: Row) => refKey({ root: row.root, path: row.entry.path })
  const found = rows.findIndex((row) => keyOf(row) === cursor.key)
  const cursorIndex = found === -1 ? Math.min(cursor.index, rows.length - 1) : found
  const cursorRow = rows[cursorIndex]

  const moveCursor = (index: number) => {
    const row = rows[index]
    if (row) setCursor({ key: keyOf(row), index })
  }

  function toggle(ref: DocRef, open: boolean) {
    setExpanded((previous) => {
      const next = new Set(previous)
      if (open) next.add(refKey(ref))
      else next.delete(refKey(ref))
      return next
    })
  }

  function move(root: DocRoot, from: DocPath, to: DocPath) {
    setExpanded((previous) => rebaseKeys(previous, root, from, to))
    onMove(root, from, to)
  }

  async function rename(ref: DocRef, name: string | null): Promise<Refusal> {
    const refusal = await onRename(ref, name)
    if (refusal === null && name !== null) setExpanded((previous) => rebaseKeys(previous, ref.root, ref.path, joinPath(parentOf(ref.path), name)))
    return refusal
  }

  const drag = useTreeDrag({ expanded, onExpand: (ref) => toggle(ref, true), onMove: move, isTaken })

  function activate(row: Row) {
    const ref = { root: row.root, path: row.entry.path }
    if (row.entry.kind !== 'dir') return onOpen(ref)
    toggle(ref, !expanded.has(refKey(ref)))
  }

  // A deleted folder's key would otherwise open a later folder made at the same path.
  const existingFolders = folderKeys(roots)
  useEffect(() => {
    setExpanded((previous) => {
      const kept = [...previous].filter((key) => existingFolders.has(key))
      return kept.length === previous.size ? previous : new Set(kept)
    })
  })

  // A row cannot be typed into while the folder holding it is shut.
  useEffect(() => {
    if (pendingRename === null) return
    setExpanded(
      (previous) =>
        new Set([
          ...previous,
          refKey({ root: pendingRename.root, path: '' }),
          ...ancestorsOf(pendingRename.path).map((path) => refKey({ root: pendingRename.root, path })),
        ]),
    )
  }, [pendingRename?.root, pendingRename?.path])

  function onKeyDown(event: KeyboardEvent<HTMLUListElement>) {
    if (!cursorRow) return
    const ref: DocRef = { root: cursorRow.root, path: cursorRow.entry.path }
    const keys: Record<string, () => void> = {
      ArrowDown: () => moveCursor(Math.min(cursorIndex + 1, rows.length - 1)),
      ArrowUp: () => moveCursor(Math.max(cursorIndex - 1, 0)),
      ArrowRight: () => cursorRow.entry.kind === 'dir' && toggle(ref, true),
      ArrowLeft: () => cursorRow.entry.kind === 'dir' && toggle(ref, false),
      Enter: () => activate(cursorRow),
      n: () => onCreate('note', ref),
      f: () => onCreate('folder', ref),
      // A tree's own row has no path to rename or delete.
      r: () => ref.path && onCommand('rename', ref),
      d: () => ref.path && onCommand('delete', ref),
    }
    const handler = keys[event.key]
    if (!handler) return
    event.preventDefault()
    handler()
  }

  const projectTop: DocRef = { root: PROJECT_ROOT, path: '' }
  const noteActions: MenuAction[] = roots.some((tree) => tree.root === PROJECT_ROOT)
    ? [
        { id: 'new-note', label: 'New Note', icon: 'plus', onSelect: () => onCreate('note', projectTop) },
        { id: 'new-folder', label: 'New Folder', icon: 'plus', onSelect: () => onCreate('folder', projectTop) },
      ]
    : []
  const paneMenu: MenuSection<MenuAction>[] = [
    { actions: [...noteActions, { id: 'new-repo', label: 'New Repo', icon: 'plus', onSelect: onCreateRepo }] },
  ]

  return (
    <nav className="flex min-h-0 flex-1 flex-col text-sm select-none" aria-label="project">
      <ContextMenu label="Project" sections={paneMenu}>
        <ul
          ref={list}
          role="tree"
          tabIndex={0}
          className="m-0 flex flex-1 list-none flex-col gap-inset overflow-auto p-0 outline-none"
          onKeyDown={onKeyDown}
          onDragLeave={drag.leaveList}
        >
          {rows.map((row, index) => {
            const ref: DocRef = { root: row.root, path: row.entry.path }
            return (
              <TreeRow
                key={refKey(ref)}
                entry={row.entry}
                root={row.root}
                depth={row.depth}
                change={row.change}
                holdsChanges={row.holdsChanges}
                changeCount={row.changeCount}
                ignored={row.ignored}
                expanded={expanded.has(refKey(ref))}
                selected={sameRef(ref, current)}
                cursor={index === cursorIndex}
                renaming={sameRef(ref, pendingRename)}
                drag={drag}
                status={row.entry.path === '' ? rootStatuses[row.root] : undefined}
                onActivate={() => activate(row)}
                onFocus={() => moveCursor(index)}
                onCreate={onCreate}
                onCommand={onCommand}
                onRename={(name) => rename(ref, name)}
                returnFocusTo={list}
              />
            )
          })}
        </ul>
      </ContextMenu>
    </nav>
  )
}
