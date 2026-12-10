import {
  isRepoRoot,
  refKey,
  repoOf,
  repoRoot,
  worktreeBranchOf,
  type DocPath,
  type DocRoot,
  type GitChange,
  type TreeEntry,
  type TreeRoot,
} from '@/types/Doc'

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
  // A repo's own row, holding a row for each of its checkouts rather than any files.
  group: boolean
}

interface RootFacts {
  changes: Record<DocPath, GitChange>
  holders: Set<DocPath>
  ignored: Set<DocPath>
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

// A repository's checkouts are grouped under its own row; a root of no repository stands alone.
interface RootGroup {
  repo?: string
  trees: TreeRoot[]
}

const checkoutRepoOf = (tree: Pick<TreeRoot, 'root' | 'branch'>) =>
  isRepoRoot(tree.root) && (tree.branch !== undefined || worktreeBranchOf(tree.root) !== undefined) ? repoOf(tree.root) : undefined

function groupsOf(roots: TreeRoot[]): RootGroup[] {
  const groups: RootGroup[] = []
  for (const tree of roots) {
    const repo = checkoutRepoOf(tree)
    const last = groups.at(-1)
    if (repo !== undefined && last?.repo === repo) last.trees.push(tree)
    else groups.push({ repo, trees: [tree] })
  }
  return groups
}

export const groupKey = (repo: string) => `group:${repo}`

export const rowKey = (row: Row) => (row.group ? groupKey(repoOf(row.root)) : refKey({ root: row.root, path: row.entry.path }))

const changeCountOf = (tree: TreeRoot) => Object.keys(tree.changes ?? {}).length

const checkoutLabel = (tree: TreeRoot) => tree.branch || worktreeBranchOf(tree.root) || 'detached'

function treeRows({ root, entries, changes = {}, ignored = [] }: TreeRoot, label: string | undefined, expanded: Set<string>, depth: number): Row[] {
  return walk(label === undefined ? entries : [rootEntry(label, entries)], root, expanded, depth, {
    changes,
    holders: holdersOf(changes),
    ignored: new Set(ignored),
  })
}

export function flatten(roots: TreeRoot[], expanded: Set<string>): Row[] {
  return groupsOf(roots).flatMap(({ repo, trees }) => {
    if (repo === undefined) return trees.flatMap((tree) => treeRows(tree, tree.label, expanded, 0))
    const changeCount = trees.reduce((sum, tree) => sum + changeCountOf(tree), 0)
    const head: Row = {
      entry: rootEntry(repo, []),
      root: repoRoot(repo),
      depth: 0,
      holdsChanges: changeCount > 0,
      changeCount,
      ignored: false,
      group: true,
    }
    return expanded.has(groupKey(repo)) ? [head, ...trees.flatMap((tree) => treeRows(tree, checkoutLabel(tree), expanded, 1))] : [head]
  })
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
      group: false,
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
  for (const tree of roots) {
    const { root, entries } = tree
    const repo = checkoutRepoOf(tree)
    if (repo !== undefined) keys.add(groupKey(repo))
    keys.add(refKey({ root, path: '' }))
    collect(entries, root)
  }
  return keys
}

// A repo shows one checkout open at a time: the chosen one opens under its repo's row, and the others fold away.
export function withCheckoutOpened(expanded: Set<string>, roots: TreeRoot[], chosen: DocRoot): Set<string> {
  const chosenTree = roots.find((tree) => tree.root === chosen)
  const chosenRepo = chosenTree && checkoutRepoOf(chosenTree)
  if (chosenRepo === undefined) return expanded
  const siblings = roots.filter((tree) => tree.root !== chosen && checkoutRepoOf(tree) === chosenRepo)
  const next = new Set(expanded)
  siblings.forEach((tree) => next.delete(refKey({ root: tree.root, path: '' })))
  next.add(groupKey(chosenRepo))
  next.add(refKey({ root: chosen, path: '' }))
  return next
}
