import { refKey, type DocRoot, type TreeEntry } from '@/types/Doc'

export interface TreeRoot {
  root: DocRoot
  entries: TreeEntry[]
  // The name of the row heading the tree. Without one the entries stand on their own.
  label?: string
}

export interface Row {
  entry: TreeEntry
  root: DocRoot
  depth: number
}

const rootEntry = (label: string, entries: TreeEntry[]): TreeEntry => ({ kind: 'dir', path: '', name: label, children: entries })

export function flatten(roots: TreeRoot[], expanded: Set<string>): Row[] {
  return roots.flatMap(({ root, entries, label }) => walk(label === undefined ? entries : [rootEntry(label, entries)], root, expanded, 0))
}

function walk(entries: TreeEntry[], root: DocRoot, expanded: Set<string>, depth: number): Row[] {
  return entries.flatMap((entry) => {
    const row: Row = { entry, root, depth }
    return entry.kind === 'dir' && expanded.has(refKey({ root, path: entry.path }))
      ? [row, ...walk(entry.children, root, expanded, depth + 1)]
      : [row]
  })
}

export function folderKeys(roots: TreeRoot[]): Set<string> {
  const keys = new Set<string>()
  const collect = (entries: TreeEntry[], root: DocRoot) =>
    entries.forEach((entry) => {
      if (entry.kind !== 'dir') return
      keys.add(refKey({ root, path: entry.path }))
      collect(entry.children, root)
    })
  for (const { root, entries } of roots) {
    keys.add(refKey({ root, path: '' }))
    collect(entries, root)
  }
  return keys
}
