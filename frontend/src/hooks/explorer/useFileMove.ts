'use client'

import { type DragEvent, useState } from 'react'
import { useAttempt } from '@/hooks/core/useAttempt'
import { useDocFiles } from '@/hooks/doc/useDocFiles'
import { movedPathOf } from '@/utils/explorer/Moves'
import type { Row } from '@/utils/explorer/Rows'

const FILE_MIME_TYPE = 'application/x-brood-file'

interface Dragged {
  root: string
  path: string
}

// Files dragged in the sidebar and dropped in a folder of the same root, which moves them there; their tabs follow. `folderOf` names the folder a row takes a drop into, or null for none, and `refusalOf` says why a file may not move, or null when it may.
export function useFileMove(
  folderOf: (row: Row) => string | null,
  onMoved: (root: string, folder: string) => void,
  refusalOf: (root: string, path: string) => string | null = () => null,
) {
  const files = useDocFiles()
  const moving = useAttempt()
  const [over, setOver] = useState<string | null>(null)

  const draggedOf = (event: DragEvent): Dragged | null => {
    const data = event.dataTransfer.getData(FILE_MIME_TYPE)
    return data ? (JSON.parse(data) as Dragged) : null
  }

  const dragPropsOf = (row: Row) => {
    const folder = folderOf(row)
    const target = folder === null ? null : { root: row.root, folder }
    return {
      draggable: row.kind === 'file',
      'data-drop-target': target !== null && over === `${target.root}:${target.folder}` ? true : undefined,
      onDragStart: (event: DragEvent) => {
        if (row.kind !== 'file') return
        event.dataTransfer.setData(FILE_MIME_TYPE, JSON.stringify({ root: row.root, path: row.path }))
        event.dataTransfer.effectAllowed = 'move'
      },
      onDragOver: (event: DragEvent) => {
        if (target === null || !event.dataTransfer.types.includes(FILE_MIME_TYPE)) return
        event.preventDefault()
        event.dataTransfer.dropEffect = 'move'
        setOver(`${target.root}:${target.folder}`)
      },
      onDragLeave: () => setOver(null),
      onDrop: (event: DragEvent) => {
        setOver(null)
        const dragged = draggedOf(event)
        if (target === null || dragged === null) return
        event.preventDefault()
        event.stopPropagation()
        const to = movedPathOf(dragged.path, target.folder)
        if (dragged.root === target.root && to === null) return
        void moving.attempt(async () => {
          if (dragged.root !== target.root || to === null) throw new Error('A file moves only within the project or repo it is in.')
          const refusal = refusalOf(dragged.root, dragged.path)
          if (refusal !== null) throw new Error(refusal)
          await files.move(target.root, dragged.path, to)
          onMoved(target.root, target.folder)
        })
      },
      onDragEnd: () => setOver(null),
    }
  }

  return { dragPropsOf, failure: moving.failure }
}
