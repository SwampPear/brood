'use client'

import type { CSSProperties, RefObject } from 'react'
import { Icon } from '@/components/core/icon/Icon'
import { ContextMenu } from '@/components/core/menu/ContextMenu'
import { Menu, type MenuAction, type MenuSection } from '@/components/core/menu/Menu'
import { ICON_BUTTON_ANCHOR } from '@/components/core/surface/IconButton'
import { ROW } from '@/components/core/surface/Row'
import type { TreeDrag } from '@/hooks/explorer/useTreeDrag'
import { sameRef, worktreeBranchOf, type CreateKind, type DocRef, type DocRoot, type GitChange, type TreeEntry } from '@/types/Doc'
import type { Refusal } from '@/types/Refusal'
import { cx } from '@/utils/Cx'
import { dropFolder } from '@/utils/Moves'
import { displayName, fileTag, iconFor } from './Files'
import { RenameRow } from './RenameRow'

export type TreeCommand = 'rename' | 'delete' | 'delete-repo' | 'close-worktree' | 'terminal'

const TINTS = ['violet', 'indigo', 'cyan', 'mint', 'gold', 'rose'].map((hue) => `var(--color-opal-${hue})`)

const INDENT = '0.85rem'

const CHANGE_LOOKS: Record<GitChange, { letter: string; color: string }> = {
  added: { letter: 'A', color: 'text-opal-mint' },
  modified: { letter: 'M', color: 'text-opal-gold' },
  removed: { letter: 'D', color: 'text-danger' },
  renamed: { letter: 'R', color: 'text-opal-indigo' },
  conflicted: { letter: 'C', color: 'text-opal-rose' },
}

const BADGE = 'shrink-0 text-[0.65rem]/[1.2] font-semibold'

const tint = (depth: number) => ({ '--tint': TINTS[depth % TINTS.length] }) as CSSProperties

const TREE_ROW = cx(
  ROW,
  'data-cursor:bg-ink/6 data-cursor:text-ink aria-selected:bg-ink/10 aria-selected:text-(--tint) data-dragging:opacity-40 data-drop:bg-(--tint)/20 data-drop:text-ink data-drop:ring-1 data-drop:ring-(--tint)/55 data-drop:ring-inset',
)

interface RowActions {
  onCreate: (kind: CreateKind, at: DocRef) => void
  onCommand: (command: TreeCommand, ref: DocRef) => void
}

function menuFor(ref: DocRef, entry: TreeEntry, isRoot: boolean, { onCreate, onCommand }: RowActions): MenuSection<MenuAction>[] {
  const what = entry.kind === 'dir' ? 'Folder' : 'Note'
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
      ? [create('note', 'New Note Here', 'plus'), create('file', 'New File Here', 'file'), create('folder', 'New Folder Here', 'plus')]
      : []
  // A repo's own row has no name to type; it can only take the repo away, and a worktree's row only the worktree.
  const acting = isRoot
    ? [
        action('terminal', 'New Terminal Here', 'terminal'),
        worktreeBranchOf(ref.root) === undefined ? action('delete-repo', 'Delete Repo', 'close', true) : closing(ref, onCommand),
      ]
    : [action('rename', `Rename ${what}`, 'file-text'), action('delete', `Delete ${what}`, 'close', true)]
  return [{ actions: [...creating, ...acting] }]
}

const closing = (ref: DocRef, onCommand: RowActions['onCommand']): MenuAction => ({
  id: 'close-worktree',
  label: 'Close Worktree',
  icon: 'close',
  danger: true,
  onSelect: () => onCommand('close-worktree', ref),
})

interface TreeRowProps extends RowActions {
  entry: TreeEntry
  root: DocRoot
  depth: number
  change?: GitChange
  holdsChanges: boolean
  changeCount: number
  ignored: boolean
  expanded: boolean
  selected: boolean
  cursor: boolean
  renaming: boolean
  drag: TreeDrag
  onActivate: () => void
  onFocus: () => void
  onRename: (name: string | null) => Promise<Refusal>
  returnFocusTo: RefObject<HTMLElement | null>
}

export function TreeRow({
  entry,
  root,
  depth,
  change,
  holdsChanges,
  changeCount,
  ignored,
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
        data-ignored={ignored || undefined}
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
            <span className={cx('min-w-0 truncate', ignored && 'opacity-45')} title={ignored ? 'ignored by git' : undefined}>
              {entry.kind === 'file' ? displayName(entry.name) : entry.name}
            </span>
            <span className="ml-auto flex shrink-0 items-center gap-[0.35rem]">
              {isRoot && worktreeBranchOf(root) !== undefined && (
                // The row behind would open or shut the worktree on the same press.
                <span className="flex" onClick={(event) => event.stopPropagation()} onDoubleClick={(event) => event.stopPropagation()}>
                  <Menu
                    label={entry.name}
                    anchorLabel={`Options for ${entry.name}`}
                    anchorClass={cx(ICON_BUTTON_ANCHOR, 'ml-0!')}
                    align="end"
                    sections={[{ actions: [closing(ref, onCommand)] }]}
                  >
                    <Icon name="ellipsis-vertical" size={14} />
                  </Menu>
                </span>
              )}
              {isRoot && changeCount > 0 && (
                <span className={cx(BADGE, 'rounded-sm bg-ink/9 px-[0.3rem] py-[0.1rem] text-ink-faint')} title={`${changeCount} changed`}>
                  {changeCount}
                </span>
              )}
              {change ? (
                <span className={cx(BADGE, CHANGE_LOOKS[change].color)} title={change}>
                  {CHANGE_LOOKS[change].letter}
                </span>
              ) : holdsChanges && !isRoot ? (
                <span className={cx(BADGE, 'text-opal-gold')} title="changes inside" role="img" aria-label="changes inside">
                  •
                </span>
              ) : (
                entry.kind === 'file' &&
                fileTag(entry.name) && (
                  <span className="rounded-sm bg-ink/9 px-[0.34rem] py-[0.1rem] text-[0.6rem]/[1.2] font-normal tracking-[0.05em] text-ink/45">
                    {fileTag(entry.name)}
                  </span>
                )
              )}
            </span>
          </>
        )}
      </li>
    </ContextMenu>
  )
}
