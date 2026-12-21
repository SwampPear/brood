'use client'

import { useState } from 'react'
import type { Renaming } from '@/components/explorer/TreeRow'
import { useDocFiles } from '@/hooks/doc/useDocFiles'
import { joinPath, parentOf } from '@/utils/core/Path'
import { rowKey, type Row } from '@/utils/explorer/Rows'

// Which row of a tree is having its name typed, and what renaming one does: its file or folder is moved, and its tabs and what is open in it follow.
export function useRenaming(onFolderMoved: (from: string, to: string) => void) {
  const files = useDocFiles()
  const [key, setKey] = useState<string | null>(null)

  // `value` is the name typed over, and `nameOf` turns what is typed into the file's own name, or refuses it.
  const renamingOf = (row: Row, value: string = row.name, nameOf: (typed: string) => string = (typed) => typed): Renaming => ({
    value,
    active: row.key === key,
    onStart: () => setKey(row.key),
    onRename: async (typed) => {
      if (/[/\\]/.test(typed)) throw new Error('A name holds no slash.')
      const to = joinPath(parentOf(row.path), nameOf(typed))
      if (row.kind === 'dir') {
        await files.moveFolder(row.root, row.path, to)
        onFolderMoved(row.key, rowKey(row.root, to))
      } else await files.move(row.root, row.path, to)
    },
    onDone: () => setKey((current) => (current === row.key ? null : current)),
  })

  return { renamingOf, start: (root: string, path: string) => setKey(rowKey(root, path)) }
}
