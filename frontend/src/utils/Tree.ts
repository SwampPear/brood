import type { DocPath, TreeEntry } from '@/types/Doc'
import { ancestorsOf, basename, isInsideFolder, joinPath, parentOf } from '@/utils/Path'

export function sortEntries(entries: TreeEntry[]): TreeEntry[] {
  return [...entries].sort((a, b) => (a.kind === b.kind ? a.name.localeCompare(b.name) : a.kind === 'dir' ? -1 : 1))
}

export function entryAt(entries: TreeEntry[], path: DocPath): TreeEntry | null {
  for (const entry of entries) {
    if (entry.path === path) return entry
    if (entry.kind === 'dir' && isInsideFolder(path, entry.path)) return entryAt(entry.children, path)
  }
  return null
}

function childrenOf(entries: TreeEntry[], folder: DocPath): TreeEntry[] {
  if (!folder) return entries
  const inside = entryAt(entries, folder)
  return inside?.kind === 'dir' ? inside.children : []
}

export function folderOf(entries: TreeEntry[], path: DocPath): DocPath {
  if (path === '') return ''
  return entryAt(entries, path)?.kind === 'dir' ? path : parentOf(path)
}

export function isNameTaken(entries: TreeEntry[], path: DocPath): boolean {
  return childrenOf(entries, parentOf(path)).some((entry) => entry.name === basename(path))
}

export function untitledIn(entries: TreeEntry[], folder: DocPath, extension = '.md'): DocPath {
  const names = new Set(childrenOf(entries, folder).map((entry) => entry.name))
  let name = `Untitled${extension}`
  for (let n = 2; names.has(name); n++) name = `Untitled ${n}${extension}`
  return joinPath(folder, name)
}

function rebasePaths(entries: TreeEntry[], folder: DocPath): TreeEntry[] {
  return entries.map((entry) => {
    const path = joinPath(folder, entry.name)
    return entry.kind === 'dir' ? { ...entry, path, children: rebasePaths(entry.children, path) } : { ...entry, path }
  })
}

function editFolder(entries: TreeEntry[], folder: DocPath, change: (children: TreeEntry[]) => TreeEntry[]): TreeEntry[] {
  if (!folder) return sortEntries(change(entries))
  return entries.map((entry) =>
    entry.kind !== 'dir' || (entry.path !== folder && !isInsideFolder(folder, entry.path))
      ? entry
      : { ...entry, children: entry.path === folder ? sortEntries(change(entry.children)) : editFolder(entry.children, folder, change) },
  )
}

export function insertEntry(entries: TreeEntry[], entry: TreeEntry): TreeEntry[] {
  return editFolder(entries, parentOf(entry.path), (children) => [...children, entry])
}

export function removeEntry(entries: TreeEntry[], path: DocPath): TreeEntry[] {
  return editFolder(entries, parentOf(path), (children) => children.filter((entry) => entry.path !== path))
}

// Callers check a move before asking for it, so one that cannot be done is a bug rather than a no-op.
export function moveEntry(entries: TreeEntry[], from: DocPath, to: DocPath): TreeEntry[] {
  if (from === to) return entries
  const moving = entryAt(entries, from)
  if (!moving) throw new Error(`Nothing at ${from} to move`)
  if (folderOf(entries, parentOf(to)) !== parentOf(to)) throw new Error(`No folder at ${parentOf(to)} to move into`)
  if (isNameTaken(entries, to)) throw new Error(`${to} is already taken`)
  const [landed] = rebasePaths([{ ...moving, name: basename(to) }], parentOf(to))
  return insertEntry(removeEntry(entries, from), landed)
}

export function fileEntry(path: DocPath): TreeEntry {
  return { kind: 'file', path, name: basename(path) }
}

export function dirEntry(path: DocPath, children: TreeEntry[] = []): TreeEntry {
  return { kind: 'dir', path, name: basename(path), children: sortEntries(children) }
}

// A tree from flat paths: the files named, and the folders on the way to them. A trailing slash names an empty folder.
export function treeOf(paths: DocPath[]): TreeEntry[] {
  return paths.reduce<TreeEntry[]>((tree, path) => {
    const folder = path.endsWith('/')
    const clean = folder ? path.slice(0, -1) : path
    const withFolders = ancestorsOf(clean).reduce(
      (built, ancestor) => (entryAt(built, ancestor) ? built : insertEntry(built, dirEntry(ancestor))),
      tree,
    )
    return entryAt(withFolders, clean) ? withFolders : insertEntry(withFolders, folder ? dirEntry(clean) : fileEntry(clean))
  }, [])
}
