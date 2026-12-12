'use client'

import { useEffect, useRef, useState, type KeyboardEvent } from 'react'
import { ContextMenu } from '@/components/core/menu/ContextMenu'
import type { MenuAction, MenuSection } from '@/components/core/menu/Menu'
import { useTreeDrag } from '@/hooks/explorer/useTreeDrag'
import { PROJECT_ROOT, type DocPath, type DocRef, type DocRoot } from '@/types/Doc'
import type { CreateKind, TreeRoot } from '@/types/Tree'
import { isRepoRoot, refKey, repoOf, sameRef } from '@/utils/doc/Roots'
import type { Refusal } from '@/types/Refusal'
import { ancestorsOf, joinPath, parentOf, rebasePath } from '@/utils/core/Path'
import type { RootStatus } from '@/utils/terminal/TerminalStates'
import { flatten, folderKeys, groupKey, rowKey, withCheckoutOpened, type Row } from '@/utils/explorer/Rows'
import { TreeRow, type TreeCommand } from './TreeRow'

export type { TreeCommand }

interface ExplorerProps {
  roots: TreeRoot[]
  current: DocRef | null
  onOpen: (ref: DocRef) => void
  // Anything chosen in a checkout chooses the checkout, whose tabs the strip then shows.
  onSelectRoot: (root: DocRoot) => void
  // The checkout chosen last, opened in the tree when it was chosen from elsewhere.
  chosenRoot: DocRoot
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
  onSelectRoot,
  chosenRoot,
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
  const found = rows.findIndex((row) => rowKey(row) === cursor.key)
  const cursorIndex = found === -1 ? Math.min(cursor.index, rows.length - 1) : found
  const cursorRow = rows[cursorIndex]

  const moveCursor = (index: number) => {
    const row = rows[index]
    if (row) setCursor({ key: rowKey(row), index })
  }

  function toggle(key: string, open: boolean) {
    setExpanded((previous) => {
      const next = new Set(previous)
      if (open) next.add(key)
      else next.delete(key)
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

  const drag = useTreeDrag({ expanded, onExpand: (ref) => toggle(refKey(ref), true), onMove: move, isTaken })

  function activate(row: Row) {
    if (!row.group) {
      if (row.root !== chosenRoot) chosenHere.current = row.root
      onSelectRoot(row.root)
    }
    if (row.entry.kind !== 'dir') return onOpen({ root: row.root, path: row.entry.path })
    toggle(rowKey(row), !expanded.has(rowKey(row)))
  }

  // A deleted folder's key would otherwise open a later folder made at the same path.
  const existingFolders = folderKeys(roots)
  useEffect(() => {
    setExpanded((previous) => {
      const kept = [...previous].filter((key) => existingFolders.has(key))
      return kept.length === previous.size ? previous : new Set(kept)
    })
  })

  // A checkout chosen from outside the tree, as from the branch menu, is switched to here once the tree shows it; one chosen by a row here is left as the row put it.
  const chosenHere = useRef<DocRoot | null>(null)
  const lastChosen = useRef(chosenRoot)
  const switchingTo = useRef<DocRoot | null>(null)
  const chosenIsShown = roots.some((tree) => tree.root === chosenRoot)
  useEffect(() => {
    if (chosenRoot !== lastChosen.current) {
      lastChosen.current = chosenRoot
      switchingTo.current = chosenRoot === chosenHere.current ? null : chosenRoot
      chosenHere.current = null
    }
    if (switchingTo.current === null || !chosenIsShown) return
    switchingTo.current = null
    setExpanded((previous) => withCheckoutOpened(previous, roots, chosenRoot))
    setCursor((previous) => ({ ...previous, key: refKey({ root: chosenRoot, path: '' }) }))
  }, [chosenRoot, chosenIsShown])

  // A row cannot be typed into while the folder holding it is shut.
  useEffect(() => {
    if (pendingRename === null) return
    setExpanded(
      (previous) =>
        new Set([
          ...previous,
          ...(isRepoRoot(pendingRename.root) ? [groupKey(repoOf(pendingRename.root))] : []),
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
      ArrowRight: () => cursorRow.entry.kind === 'dir' && toggle(rowKey(cursorRow), true),
      ArrowLeft: () => cursorRow.entry.kind === 'dir' && toggle(rowKey(cursorRow), false),
      Enter: () => activate(cursorRow),
      // A repo's own row holds checkouts, not files.
      n: () => !cursorRow.group && onCreate('note', ref),
      f: () => !cursorRow.group && onCreate('folder', ref),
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
                key={rowKey(row)}
                group={row.group}
                entry={row.entry}
                root={row.root}
                depth={row.depth}
                change={row.change}
                holdsChanges={row.holdsChanges}
                ignored={row.ignored}
                expanded={expanded.has(rowKey(row))}
                selected={!row.group && sameRef(ref, current)}
                cursor={index === cursorIndex}
                renaming={!row.group && sameRef(ref, pendingRename)}
                drag={drag}
                status={!row.group && row.entry.path === '' ? rootStatuses[row.root] : undefined}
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
