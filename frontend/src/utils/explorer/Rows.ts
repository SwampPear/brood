import type { TreeEntry, TreeRoot } from '@/types/Tree'

export interface Row {
  key: string // `<root>:<path>`; a root's own row has an empty path.
  root: string
  path: string
  name: string
  kind: 'group' | 'dir' | 'file'
  depth: number
  open: boolean
}

export const rowKey = (root: string, path: string) => `${root}:${path}`

// A root's row starts open and a folder's starts closed; `toggled` holds the rows the person has turned the other way.
export const isOpen = (kind: Row['kind'], key: string, toggled: ReadonlySet<string>) => (kind === 'group') !== toggled.has(key)

function entryRows(root: string, entries: TreeEntry[], depth: number, toggled: ReadonlySet<string>): Row[] {
  return entries.flatMap((entry) => {
    const key = rowKey(root, entry.path)
    const kind = entry.kind
    const open = kind === 'dir' && isOpen(kind, key, toggled)
    const row: Row = { key, root, path: entry.path, name: entry.name, kind, depth, open }
    return open ? [row, ...entryRows(root, entry.children ?? [], depth + 1, toggled)] : [row]
  })
}

// The rows to draw, top to bottom: each root, and under an open one its entries, and under an open folder its own.
export function flatten(roots: TreeRoot[], toggled: ReadonlySet<string>): Row[] {
  return roots.flatMap((tree) => {
    const key = rowKey(tree.root, '')
    const open = isOpen('group', key, toggled)
    const row: Row = { key, root: tree.root, path: '', name: tree.label, kind: 'group', depth: 0, open }
    return open ? [row, ...entryRows(tree.root, tree.entries, 1, toggled)] : [row]
  })
}
