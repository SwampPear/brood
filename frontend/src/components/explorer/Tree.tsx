'use client'

import { useState } from 'react'
import { Failure } from '@/components/form/Failure'
import { useTabs } from '@/hooks/tabs/useTabs'
import { useTree } from '@/hooks/explorer/useTree'
import { flatten, type Row } from '@/utils/explorer/Rows'
import { TreeRow } from './TreeRow'

export function Tree() {
  const { roots, error } = useTree()
  const [toggled, setToggled] = useState<ReadonlySet<string>>(() => new Set())
  const tabs = useTabs()

  function activate(row: Row) {
    const { key, kind } = row
    if (kind === 'file') return tabs.openFile(row.root, row.path)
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
          <TreeRow key={row.key} row={row} selected={row.key === tabs.activeId} onActivate={() => activate(row)} />
        ))}
      </div>
    </>
  )
}
