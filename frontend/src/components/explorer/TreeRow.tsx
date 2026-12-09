'use client'

import type { CSSProperties, RefObject } from 'react'
import { Icon } from '@/components/core/icon/Icon'
import { ContextMenu } from '@/components/core/menu/ContextMenu'
import type { MenuAction, MenuSection } from '@/components/core/menu/Menu'
import { OptionsMenu } from '@/components/core/menu/OptionsMenu'
import { ROW } from '@/components/core/surface/Row'
import { StatusDot } from '@/components/terminal/StatusDot'
import type { TreeDrag } from '@/hooks/explorer/useTreeDrag'
import { sameRef, worktreeBranchOf, type CreateKind, type DocRef, type DocRoot, type GitChange, type TreeEntry } from '@/types/Doc'
import type { Refusal } from '@/types/Refusal'
import { cx } from '@/utils/Cx'
import { dropFolder } from '@/utils/Moves'
import type { RootStatus } from '@/utils/TerminalStates'
import { displayName, fileTag, iconFor } from './Files'
import { RenameRow } from './RenameRow'

export type TreeCommand = 'rename' | 'delete' | 'repo-settings' | 'delete-worktree'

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

const commandAction = (
  ref: DocRef,
  onCommand: RowActions['onCommand'],
  command: TreeCommand,
  label: string,
  icon: MenuAction['icon'],
  danger = false,
): MenuAction => ({ id: command, label, icon, danger, onSelect: () => onCommand(command, ref) })

const worktreeActions = (ref: DocRef, onCommand: RowActions['onCommand']) => [
  commandAction(ref, onCommand, 'delete-worktree', 'Delete Worktree', 'close', true),
]

function menuFor(
  ref: DocRef,
  entry: TreeEntry,
  isRoot: boolean,
  group: boolean,
  depth: number,
  { onCreate, onCommand }: RowActions,
): MenuSection<MenuAction>[] {
  const settings = commandAction(ref, onCommand, 'repo-settings', 'Repo Settings', 'settings')
  if (group) return [{ actions: [settings] }]
  const what = entry.kind === 'dir' ? 'Folder' : 'Note'
  const action = (command: TreeCommand, label: string, icon: MenuAction['icon'], danger = false) =>
    commandAction(ref, onCommand, command, label, icon, danger)
  const create = (kind: CreateKind, label: string, icon: MenuAction['icon']): MenuAction => ({
    id: `create-${kind}`,
    label,
    icon,
    onSelect: () => onCreate(kind, ref),
  })
  const creating = entry.kind === 'dir' ? [create('file', 'New File Here', 'file'), create('folder', 'New Folder Here', 'plus')] : []
  // A root's row has no name to type: a repo standing alone leads to its settings, a worktree's row can only take the worktree away, and a checkout's leaves the settings to its repo's row.
  const acting = isRoot
    ? worktreeBranchOf(ref.root) !== undefined
      ? worktreeActions(ref, onCommand)
      : depth === 0
        ? [settings]
        : []
    : [action('rename', `Rename ${what}`, 'file-text'), action('delete', `Delete ${what}`, 'close', true)]
  return [{ actions: [...creating, ...acting] }]
}

interface TreeRowProps extends RowActions {
  entry: TreeEntry
  group: boolean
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
  // What the terminals open in this root are doing, on a root's own row.
  status?: RootStatus
  onActivate: () => void
  onFocus: () => void
  onRename: (name: string | null) => Promise<Refusal>
  returnFocusTo: RefObject<HTMLElement | null>
}

export function TreeRow({
  entry,
  group,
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
  status,
  onActivate,
  onFocus,
  onCreate,
  onCommand,
  onRename,
  returnFocusTo,
}: TreeRowProps) {
  const ref: DocRef = { root, path: entry.path }
  const isRoot = entry.path === ''
  const isCheckout = isRoot && depth > 0

  return (
    <ContextMenu label={entry.name} sections={menuFor(ref, entry, isRoot, group, depth, { onCreate, onCommand })}>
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
        onDragOver={group ? undefined : (event) => drag.overRow(event, root, entry)}
        onDrop={group ? undefined : (event) => drag.drop(event, { root, path: dropFolder(entry) })}
        onDragEnd={drag.end}
      >
        {isCheckout ? (
          <Icon name="branch" size={14} className="shrink-0" />
        ) : entry.kind === 'dir' ? (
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
              {status && <StatusDot state={status.state} label={status.label} />}
              {isRoot && worktreeBranchOf(root) !== undefined && (
                // The row behind would open or shut the worktree on the same press.
                <span className="flex" onClick={(event) => event.stopPropagation()} onDoubleClick={(event) => event.stopPropagation()}>
                  <OptionsMenu label={entry.name} sections={[{ actions: worktreeActions(ref, onCommand) }]} />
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
