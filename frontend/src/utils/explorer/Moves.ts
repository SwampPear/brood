import type { DocPath, DocRef } from '@/types/Doc'
import type { TreeEntry } from '@/types/Tree'
import { basename, isInsideFolder, joinPath, parentOf } from '@/utils/core/Path'

export function dropFolder(entry: TreeEntry): DocPath {
  return entry.kind === 'dir' ? entry.path : parentOf(entry.path)
}

export function movable(from: DocRef, to: DocRef): boolean {
  if (from.root !== to.root) return false
  return to.path !== parentOf(from.path) && to.path !== from.path && !isInsideFolder(to.path, from.path)
}

export function landingPath(from: DocRef, into: DocRef): DocPath {
  return joinPath(into.path, basename(from.path))
}
