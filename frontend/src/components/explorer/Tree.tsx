'use client'

import { Failure } from '@/components/form/Failure'
import { useTabs } from '@/hooks/tabs/useTabs'
import { useToggled } from '@/hooks/explorer/useToggled'
import { useTree } from '@/hooks/explorer/useTree'
import { withoutAgents } from '@/utils/agents/Agents'
import { flatten, type Row } from '@/utils/explorer/Rows'
import { TreeRow } from './TreeRow'

export function Tree() {
  const { roots, error } = useTree()
  const { toggled, toggle } = useToggled()
  const tabs = useTabs()

  function activate(row: Row) {
    if (row.kind === 'file') tabs.openFile(row.root, row.path)
    else if (row.kind === 'checkout' && row.root !== tabs.checkout) {
      tabs.chooseCheckout(row.root)
      if (toggled.has(row.key)) toggle(row.key) // Closed when it was last on show, and opened by being chosen.
    } else toggle(row.key)
  }

  return (
    <>
      <Failure message={error} className="px-pad text-xs" />
      <div role="tree" aria-label="Files" className="flex min-h-0 flex-1 flex-col gap-px overflow-y-auto">
        {flatten(roots.map(withoutAgents), toggled, tabs.checkout).map((row) => (
          <TreeRow key={row.key} row={row} selected={row.key === tabs.activeId} onActivate={() => activate(row)} />
        ))}
      </div>
    </>
  )
}
