import type { DocPath } from '@/types/Doc'
import type { TreeEntry } from '@/types/Tree'
import { ancestorsOf, basename, isInsideFolder, joinPath, parentOf } from '@/utils/core/Path'

function sortEntries(entries: TreeEntry[]): TreeEntry[] {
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

export function fileEntry(path: DocPath): TreeEntry {
  return { kind: 'file', path, name: basename(path) }
}

function dirEntry(path: DocPath, children: TreeEntry[] = []): TreeEntry {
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
