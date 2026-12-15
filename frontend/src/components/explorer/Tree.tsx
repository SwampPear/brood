'use client'

import { useState } from 'react'
import { Failure } from '@/components/form/Failure'
import { useTree } from '@/hooks/explorer/useTree'
import { flatten } from '@/utils/explorer/Rows'
import { TreeRow } from './TreeRow'

export function Tree() {
  const { roots, error } = useTree()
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
    <>
      <Failure message={error} className="px-[0.4rem] text-xs" />
      <div role="tree" aria-label="Files" className="flex min-h-0 flex-1 flex-col gap-px overflow-y-auto">
        {flatten(roots, toggled).map((row) => (
          <TreeRow key={row.key} row={row} selected={row.key === selected} onActivate={() => activate(row.key, row.kind)} />
        ))}
      </div>
    </>
  )
}
