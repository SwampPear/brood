'use client'

import { useState } from 'react'
import type { TreeRoot } from '@/types/Tree'
import { flatten } from '@/utils/explorer/Rows'
import { TreeRow } from './TreeRow'

interface TreeProps {
  roots: TreeRoot[]
}

export function Tree({ roots }: TreeProps) {
  const [toggled, setToggled] = useState<ReadonlySet<string>>(() => new Set())
  const [selected, setSelected] = useState<string | null>(null)

  function activate(key: string, kind: 'group' | 'dir' | 'file') {
    if (kind === 'file') return setSelected(key)
    setToggled((previous) => {
      const next = new Set(previous)
      if (!next.delete(key)) next.add(key)
      return next
    })
  }

  return (
    <div role="tree" aria-label="Files" className="flex min-h-0 flex-1 flex-col gap-px overflow-y-auto">
      {flatten(roots, toggled).map((row) => (
        <TreeRow key={row.key} row={row} selected={row.key === selected} onActivate={() => activate(row.key, row.kind)} />
      ))}
    </div>
  )
}
