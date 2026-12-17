import type { NamedFiles } from '@/types/NamedFiles'
import { PROJECT_ROOT, type TreeEntry, type TreeRoot } from '@/types/Tree'

// The name of the one a path from the project's folder is kept at, or null for any other file.
function nameAt(kind: NamedFiles, path: string): string | null {
  const inside = path.startsWith(`${kind.folder}/`) ? path.slice(kind.folder.length + 1) : ''
  return /^([^/.][^/]*)\.md$/.exec(inside)?.[1] ?? null
}

export const namedFileOf = (kind: NamedFiles, root: string, path: string) => (root === PROJECT_ROOT ? nameAt(kind, path) : null)

// The file one of that name is kept in. A name no file can have is refused.
export function namedPathOf(kind: NamedFiles, name: string): string {
  if (/[/\\:]/.test(name) || name.startsWith('.')) throw new Error(`${name} cannot name ${kind.noun}: use no slash, colon or leading dot.`)
  return `${kind.folder}/${name}.md`
}

const isOneOf = (kind: NamedFiles, entry: TreeEntry) => entry.kind === 'file' && nameAt(kind, entry.path) !== null

const folderIn = (kind: NamedFiles, tree: TreeRoot) =>
  tree.root === PROJECT_ROOT ? tree.entries.find((entry) => entry.path === kind.folder) : undefined

// The project's files of a kind as a tree of their own, which the sidebar shows apart from the rest.
export const namedTreeOf = (kind: NamedFiles, roots: TreeRoot[]): TreeRoot => ({
  root: PROJECT_ROOT,
  label: kind.label,
  branch: null,
  entries: roots.flatMap((tree) => folderIn(kind, tree)?.children?.filter((entry) => isOneOf(kind, entry)) ?? []),
})

// A root without its files of a kind, nor their folder unless it holds something else.
export function withoutNamed(kind: NamedFiles, tree: TreeRoot): TreeRoot {
  const folder = folderIn(kind, tree)
  if (!folder) return tree
  const others = folder.children?.filter((entry) => !isOneOf(kind, entry)) ?? []
  return {
    ...tree,
    entries: tree.entries.flatMap((entry) => (entry !== folder ? [entry] : others.length > 0 ? [{ ...folder, children: others }] : [])),
  }
}

// The first free name for a new one. Names are compared without their case, which a disk may ignore.
export function untitledName(taken: string[]): string {
  const lowered = taken.map((name) => name.toLowerCase())
  let name = 'Untitled'
  for (let n = 2; lowered.includes(name.toLowerCase()); n++) name = `Untitled ${n}`
  return name
}
