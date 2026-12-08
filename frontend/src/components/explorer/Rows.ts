import { refKey, type DocPath, type DocRoot, type GitChange, type TreeEntry, type TreeRoot } from '@/types/Doc'

export interface Row {
  entry: TreeEntry
  root: DocRoot
  depth: number
  change?: GitChange
  // A folder with a change somewhere inside it.
  holdsChanges: boolean
  // On a tree's own row, how many paths in it changed.
  changeCount: number
  ignored: boolean
  // On a repository's own row, the branch its open checkout is on.
  branch?: string
}

interface RootFacts {
  changes: Record<DocPath, GitChange>
  holders: Set<DocPath>
  ignored: Set<DocPath>
  branch?: string
}

const rootEntry = (label: string, entries: TreeEntry[]): TreeEntry => ({ kind: 'dir', path: '', name: label, children: entries })

function holdersOf(changes: Record<DocPath, GitChange>): Set<DocPath> {
  const holders = new Set<DocPath>()
  for (const path of Object.keys(changes)) {
    holders.add('')
    const segments = path.split('/').slice(0, -1)
    segments.forEach((_, index) => holders.add(segments.slice(0, index + 1).join('/')))
  }
  return holders
}

export function flatten(roots: TreeRoot[], expanded: Set<string>): Row[] {
  return roots.flatMap(({ root, entries, label, changes = {}, ignored = [], branch }) =>
    walk(label === undefined ? entries : [rootEntry(label, entries)], root, expanded, 0, {
      changes,
      holders: holdersOf(changes),
      ignored: new Set(ignored),
      branch,
    }),
  )
}

function walk(entries: TreeEntry[], root: DocRoot, expanded: Set<string>, depth: number, facts: RootFacts): Row[] {
  return entries.flatMap((entry) => {
    const row: Row = {
      entry,
      root,
      depth,
      change: facts.changes[entry.path],
      holdsChanges: entry.kind === 'dir' && facts.holders.has(entry.path),
      changeCount: entry.path === '' ? Object.keys(facts.changes).length : 0,
      ignored: facts.ignored.has(entry.path),
      branch: entry.path === '' ? facts.branch : undefined,
    }
    return entry.kind === 'dir' && expanded.has(refKey({ root, path: entry.path }))
      ? [row, ...walk(entry.children, root, expanded, depth + 1, facts)]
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
