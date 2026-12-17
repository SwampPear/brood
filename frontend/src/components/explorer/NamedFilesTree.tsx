'use client'

import { ContextMenu } from '@/components/core/ContextMenu'
import { ICON_BUTTON } from '@/components/core/IconButton'
import { Failure } from '@/components/form/Failure'
import { Icon } from '@/components/icon/Icon'
import { useAttempt } from '@/hooks/core/useAttempt'
import { useToggled } from '@/hooks/explorer/useToggled'
import { useTree } from '@/hooks/explorer/useTree'
import { useTabs } from '@/hooks/tabs/useTabs'
import type { NamedFiles } from '@/types/NamedFiles'
import { PROJECT_ROOT } from '@/types/Tree'
import { menuOf, section } from '@/utils/core/Menus'
import { createDoc } from '@/utils/doc/Docs'
import { namedPathOf, namedTreeOf, untitledName } from '@/utils/explorer/NamedFiles'
import { flatten } from '@/utils/explorer/Rows'
import { displayName } from '@/utils/file/Files'
import { TreeRow } from './TreeRow'

interface NamedFilesTreeProps {
  kind: NamedFiles
  dimmed?: string[] // The names of those shown as not in use.
}

// The project's agents or its automations, over its files. A new one is a file from the start, so it is saved and listed as every other is.
export function NamedFilesTree({ kind, dimmed = [] }: NamedFilesTreeProps) {
  const { project, roots } = useTree()
  const tabs = useTabs()
  const { toggled, toggle } = useToggled()
  const making = useAttempt()
  if (project === null) return null
  const tree = namedTreeOf(kind, roots)

  const make = () =>
    void making.attempt(async () => {
      const path = namedPathOf(kind, untitledName(tree.entries.map((entry) => displayName(entry.name))))
      await createDoc(PROJECT_ROOT, path, kind.newText)
      tabs.openFile(PROJECT_ROOT, path)
    })

  const add = (
    <button
      type="button"
      className={`${ICON_BUTTON} ml-auto`}
      aria-label={kind.newLabel}
      title={kind.newLabel}
      disabled={making.busy}
      onClick={(event) => {
        event.stopPropagation()
        make()
      }}
      onKeyDown={(event) => event.stopPropagation()}
    >
      <Icon name="plus" size={12} />
    </button>
  )

  return (
    <>
      <ContextMenu label={kind.label} sections={menuOf(section({ id: 'new', label: kind.newLabel, icon: 'plus', onSelect: make }))}>
        <div role="tree" aria-label={kind.label} className="flex max-h-1/3 shrink-0 flex-col gap-px overflow-y-auto">
          {flatten([tree], toggled).map((row) => (
            <TreeRow
              key={row.key}
              row={row}
              icon={kind.icon}
              dimmed={row.kind === 'file' && dimmed.includes(displayName(row.name))}
              selected={row.key === tabs.activeId}
              action={row.kind === 'group' && add}
              onActivate={() => (row.kind === 'file' ? tabs.openFile(row.root, row.path) : toggle(row.key))}
            />
          ))}
        </div>
      </ContextMenu>
      <Failure message={making.failure} className="px-pad text-xs" />
    </>
  )
}
