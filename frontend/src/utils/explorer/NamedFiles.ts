import type { NamedFiles } from '@/types/NamedFiles'
import { PROJECT_ROOT, type TreeEntry, type TreeRoot } from '@/types/Tree'

// The name of the one a path from the project's folder is kept at, its path inside the kind's folder without `.md`, or null for any other file.
function nameAt(kind: NamedFiles, path: string): string | null {
  const inside = path.startsWith(`${kind.folder}/`) ? path.slice(kind.folder.length + 1) : ''
  return /^((?:[^/.][^/]*\/)*[^/.][^/]*)\.md$/.exec(inside)?.[1] ?? null
}

export const namedFileOf = (kind: NamedFiles, root: string, path: string) => (root === PROJECT_ROOT ? nameAt(kind, path) : null)

// The file one of that name is kept in; a slash puts it in a folder of the kind's folder. A name no file can have is refused.
export function namedPathOf(kind: NamedFiles, name: string): string {
  if (/[\\:]/.test(name) || name.split('/').some((part) => part === '' || part.startsWith('.')))
    throw new Error(`${name} cannot name ${kind.noun}: use no colon, and no empty part or leading dot between slashes.`)
  return `${kind.folder}/${name}.md`
}

const isOneOf = (kind: NamedFiles, entry: TreeEntry) => entry.kind === 'file' && nameAt(kind, entry.path) !== null

const isShownFolder = (entry: TreeEntry) => entry.kind === 'dir' && !entry.name.startsWith('.')

const folderIn = (kind: NamedFiles, tree: TreeRoot) =>
  tree.root === PROJECT_ROOT ? tree.entries.find((entry) => entry.path === kind.folder) : undefined

// The files of a kind among some entries and the folders they sit in, every folder kept so an empty one shows.
const namedIn = (kind: NamedFiles, entries: TreeEntry[]): TreeEntry[] =>
  entries.flatMap((entry) =>
    isShownFolder(entry) ? [{ ...entry, children: namedIn(kind, entry.children ?? []) }] : isOneOf(kind, entry) ? [entry] : [],
  )

// What is left of some entries without the files of a kind and the folders that held only them.
const othersIn = (kind: NamedFiles, entries: TreeEntry[]): TreeEntry[] =>
  entries.flatMap((entry) => {
    if (isOneOf(kind, entry)) return []
    if (!isShownFolder(entry)) return [entry]
    const children = othersIn(kind, entry.children ?? [])
    return children.length > 0 ? [{ ...entry, children }] : []
  })

// The project's files of a kind as a tree of their own, which the sidebar shows apart from the rest.
export const namedTreeOf = (kind: NamedFiles, roots: TreeRoot[]): TreeRoot => ({
  root: PROJECT_ROOT,
  label: kind.label,
  branch: null,
  entries: roots.flatMap((tree) => namedIn(kind, folderIn(kind, tree)?.children ?? [])),
})

// A root without its files of a kind, nor their folders unless they hold something else.
export function withoutNamed(kind: NamedFiles, tree: TreeRoot): TreeRoot {
  const folder = folderIn(kind, tree)
  if (!folder) return tree
  const others = othersIn(kind, folder.children ?? [])
  return {
    ...tree,
    entries: tree.entries.flatMap((entry) => (entry !== folder ? [entry] : others.length > 0 ? [{ ...folder, children: others }] : [])),
  }
}

// The entries of a folder in the tree of a kind, the kind's own folder at its top.
export function entriesAt(tree: TreeRoot, folder: string): TreeEntry[] {
  const find = (entries: TreeEntry[]): TreeEntry[] | null => {
    for (const entry of entries) {
      if (entry.path === folder) return entry.children ?? []
      if (entry.kind === 'dir' && folder.startsWith(`${entry.path}/`)) return find(entry.children ?? [])
    }
    return null
  }
  return find(tree.entries) ?? tree.entries
}

// The first free name for a new one. Names are compared without their case, which a disk may ignore.
export function untitledName(taken: string[]): string {
  const lowered = taken.map((name) => name.toLowerCase())
  let name = 'Untitled'
  for (let n = 2; lowered.includes(name.toLowerCase()); n++) name = `Untitled ${n}`
  return name
}
