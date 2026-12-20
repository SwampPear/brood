'use client'

import { useDocFiles } from '@/hooks/doc/useDocFiles'
import { useDocText } from '@/hooks/doc/useDocText'
import type { NamedFiles } from '@/types/NamedFiles'
import { PROJECT_ROOT } from '@/types/Tree'
import { basename, joinPath, parentOf } from '@/utils/core/Path'
import { namedPathOf } from '@/utils/explorer/NamedFiles'

// The file behind the page of an agent or an automation, titled without its folder, which a rename keeps. What was just typed is saved before the file is renamed or deleted, and its tab goes with it.
export function useNamedFile(kind: NamedFiles, name: string, shown: boolean) {
  const path = namedPathOf(kind, name)
  const doc = useDocText(PROJECT_ROOT, path, shown)
  const files = useDocFiles()
  return {
    path,
    title: basename(name),
    doc,
    rename: (to: string) => files.move(PROJECT_ROOT, path, namedPathOf(kind, joinPath(parentOf(name), to))),
    remove: () => files.remove(PROJECT_ROOT, path),
  }
}
