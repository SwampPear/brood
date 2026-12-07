'use client'

import type { CSSProperties, RefObject } from 'react'
import { ContextMenu } from '@/components/core/ContextMenu'
import { Icon } from '@/components/core/Icon'
import type { MenuAction, MenuSection } from '@/components/core/Menu'
import { ROW } from '@/components/core/Row'
import type { TreeDrag } from '@/hooks/explorer/useTreeDrag'
import { sameRef, type CreateKind, type DocRef, type DocRoot, type TreeEntry } from '@/types/Doc'
import type { Refusal } from '@/types/Refusal'
import { cx } from '@/utils/Cx'
import { dropFolder } from '@/utils/Moves'
import { displayName, fileTag, iconFor } from './Files'
import { RenameRow } from './RenameRow'

export type TreeCommand = 'rename' | 'delete' | 'delete-repo'

const TINTS = ['violet', 'indigo', 'cyan', 'mint', 'gold', 'rose'].map((hue) => `var(--color-opal-${hue})`)

const INDENT = '0.85rem'

const tint = (depth: number) => ({ '--tint': TINTS[depth % TINTS.length] }) as CSSProperties

const TREE_ROW = cx(
  ROW,
  'data-cursor:bg-ink/6 data-cursor:text-ink aria-selected:bg-ink/10 aria-selected:text-(--tint) data-dragging:opacity-40 data-drop:bg-(--tint)/20 data-drop:text-ink data-drop:ring-1 data-drop:ring-(--tint)/55 data-drop:ring-inset',
)

interface RowActions {
  onCreate: (kind: CreateKind, at: DocRef) => void
  onCommand: (command: TreeCommand, ref: DocRef) => void
}

function menuFor(ref: DocRef, entry: TreeEntry, isRoot: boolean, { onCreate, onCommand }: RowActions): MenuSection[] {
  const what = entry.kind === 'dir' ? 'folder' : 'note'
  const action = (command: TreeCommand, label: string, icon: MenuAction['icon'], danger = false): MenuAction => ({
    id: command,
    label,
    icon,
    danger,
    onSelect: () => onCommand(command, ref),
  })
  const create = (kind: CreateKind, label: string, icon: MenuAction['icon']): MenuAction => ({
    id: `create-${kind}`,
    label,
    icon,
    onSelect: () => onCreate(kind, ref),
  })
  const creating =
    entry.kind === 'dir'
      ? [create('note', 'New note here', 'plus'), create('file', 'New file here', 'file'), create('folder', 'New folder here', 'plus')]
      : []
  // A tree's own row has no name to type. The project's row has nothing to remove either; a repo's row can take the repo away.
  const acting = isRoot
    ? ref.root === 'project'
      ? []
      : [action('delete-repo', 'Delete repo…', 'close', true)]
    : [action('rename', `Rename ${what}`, 'file-text'), action('delete', `Delete ${what}…`, 'close', true)]
  return [{ actions: [...creating, ...acting] }]
}

interface TreeRowProps extends RowActions {
  entry: TreeEntry
  root: DocRoot
  depth: number
  expanded: boolean
  selected: boolean
  cursor: boolean
  renaming: boolean
  drag: TreeDrag
  onActivate: () => void
  onFocus: () => void
  onRename: (name: string | null) => Refusal
  returnFocusTo: RefObject<HTMLElement | null>
}

export function TreeRow({
  entry,
  root,
  depth,
  expanded,
  selected,
  cursor,
  renaming,
  drag,
  onActivate,
  onFocus,
  onCreate,
  onCommand,
  onRename,
  returnFocusTo,
}: TreeRowProps) {
  const ref: DocRef = { root, path: entry.path }
  const isRoot = entry.path === ''

  return (
    <ContextMenu label={entry.name} sections={menuFor(ref, entry, isRoot, { onCreate, onCommand })}>
      <li
        className={TREE_ROW}
        style={{ ...tint(depth), paddingLeft: `calc(0.4rem + ${depth} * ${INDENT})` }}
        role="treeitem"
        aria-label={entry.name}
        aria-selected={selected}
        aria-expanded={entry.kind === 'dir' ? expanded : undefined}
        data-cursor={cursor || undefined}
        data-dragging={sameRef(ref, drag.dragging) || undefined}
        data-drop={sameRef(ref, drag.target) || undefined}
        draggable={!renaming && !isRoot}
        onClick={() => {
          onFocus()
          onActivate()
        }}
        onDoubleClick={() => !isRoot && !renaming && onCommand('rename', ref)}
        // The pane behind the rows has a menu of its own, and a right-clicked row has answered the question.
        onContextMenu={(event) => {
          event.stopPropagation()
          onFocus()
        }}
        onDragStart={(event) => drag.start(event, ref)}
        onDragOver={(event) => drag.overRow(event, root, entry)}
        onDrop={(event) => drag.drop(event, { root, path: dropFolder(entry) })}
        onDragEnd={drag.end}
      >
        {entry.kind === 'dir' ? (
          <Icon name="caret-down" size={14} className={cx('shrink-0', expanded && '[--icon-d:var(--icon-d-active)]')} />
        ) : (
          <Icon name={iconFor(entry.path)} size={14} className="shrink-0" />
        )}
        {renaming ? (
          <RenameRow entry={entry} onDone={onRename} returnFocusTo={returnFocusTo} />
        ) : (
          <>
            <span className="min-w-0 truncate">{entry.kind === 'file' ? displayName(entry.name) : entry.name}</span>
            {isRoot ? (
              <span
                className={cx('ml-auto flex shrink-0', root === 'project' ? 'text-opal-violet' : 'text-opal-cyan')}
                title={root === 'project' ? 'project' : 'repo'}
              >
                <Icon name={root === 'project' ? 'book' : 'package'} size={14} />
              </span>
            ) : (
              entry.kind === 'file' &&
              fileTag(entry.name) && (
                <span className="ml-auto shrink-0 rounded-sm bg-ink/9 px-[0.34rem] py-[0.1rem] text-[0.6rem]/[1.2] font-normal tracking-[0.05em] text-ink/45">
                  {fileTag(entry.name)}
                </span>
              )
            )}
          </>
        )}
      </li>
    </ContextMenu>
  )
}
