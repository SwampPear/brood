import type { TreeEntry, TreeRoot } from '@/types/Tree'
import { checkoutNameOf, isWorktree, repoOf } from './Roots'

export interface Row {
  key: string // `<root>:<path>`; a root's own row has an empty path.
  root: string
  path: string
  name: string
  kind: 'group' | 'checkout' | 'dir' | 'file'
  depth: number
  open: boolean
}

export const rowKey = (root: string, path: string) => `${root}:${path}`

// A repository's row is over those of its checkouts, and its own checkout has the key of its root.
const repositoryKey = (root: string) => `checkouts:${root}`

// A root's row starts open and a folder's starts closed; `toggled` holds the rows the person has turned the other way.
const isOpen = (kind: Row['kind'], key: string, toggled: ReadonlySet<string>) => (kind === 'group') !== toggled.has(key)

function entryRows(root: string, entries: TreeEntry[], depth: number, toggled: ReadonlySet<string>): Row[] {
  return entries.flatMap((entry) => {
    const key = rowKey(root, entry.path)
    const kind = entry.kind
    const open = kind === 'dir' && isOpen(kind, key, toggled)
    const row: Row = { key, root, path: entry.path, name: entry.name, kind, depth, open }
    return open ? [row, ...entryRows(root, entry.children ?? [], depth + 1, toggled)] : [row]
  })
}

// The rows to draw, top to bottom: each root, and under an open one its entries, and under an open folder its own. A repository's checkouts are under one row, and only the one on show is ever open.
export function flatten(roots: TreeRoot[], toggled: ReadonlySet<string>, checkout: string | null = null): Row[] {
  const checkoutRows = (tree: TreeRoot): Row[] => {
    const key = rowKey(tree.root, '')
    const open = tree.root === checkout && !toggled.has(key)
    const row: Row = { key, root: tree.root, path: '', name: checkoutNameOf(tree), kind: 'checkout', depth: 1, open }
    return open ? [row, ...entryRows(tree.root, tree.entries, 2, toggled)] : [row]
  }
  return roots.flatMap((tree) => {
    if (isWorktree(tree.root)) return []
    const key = tree.branch === null ? rowKey(tree.root, '') : repositoryKey(tree.root)
    const open = isOpen('group', key, toggled)
    const row: Row = { key, root: tree.root, path: '', name: tree.label, kind: 'group', depth: 0, open }
    if (!open) return [row]
    if (tree.branch === null) return [row, ...entryRows(tree.root, tree.entries, 1, toggled)]
    const worktrees = roots.filter((one) => isWorktree(one.root) && repoOf(one.root) === repoOf(tree.root))
    return [row, ...[tree, ...worktrees].flatMap(checkoutRows)]
  })
}
