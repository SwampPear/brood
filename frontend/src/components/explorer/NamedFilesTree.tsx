'use client'

import { useState } from 'react'
import { ContextMenu } from '@/components/core/ContextMenu'
import { ICON_BUTTON } from '@/components/core/IconButton'
import { TextPrompt } from '@/components/dialog/TextPrompt'
import { Failure } from '@/components/form/Failure'
import { Icon } from '@/components/icon/Icon'
import { useAttempt } from '@/hooks/core/useAttempt'
import { useToggled } from '@/hooks/explorer/useToggled'
import { useTree } from '@/hooks/explorer/useTree'
import { useTabs } from '@/hooks/tabs/useTabs'
import type { NamedFiles } from '@/types/NamedFiles'
import { PROJECT_ROOT } from '@/types/Tree'
import { menuOf, section } from '@/utils/core/Menus'
import { joinPath, parentOf } from '@/utils/core/Path'
import { createDoc, createFolder } from '@/utils/doc/Docs'
import { entriesAt, namedFileOf, namedTreeOf, untitledName } from '@/utils/explorer/NamedFiles'
import { flatten, rowKey, type Row } from '@/utils/explorer/Rows'
import { displayName } from '@/utils/file/Files'
import { TreeRow } from './TreeRow'

interface NamedFilesTreeProps {
  kind: NamedFiles
  dimmed?: string[] // The names of those shown as not in use.
}

// The project's agents or its automations, over its files, in folders of their own. A new one is a file from the start, so it is saved and listed as every other is.
export function NamedFilesTree({ kind, dimmed = [] }: NamedFilesTreeProps) {
  const { project, roots } = useTree()
  const tabs = useTabs()
  const { toggled, toggle } = useToggled()
  const making = useAttempt()
  const [folderMadeIn, setFolderMadeIn] = useState<string | null>(null)
  if (project === null) return null
  const tree = namedTreeOf(kind, roots)

  // The folder a right click on a row makes in: the one it is, or the one a file is in; the heading's is the kind's own.
  const folderOf = (row: Row) => (row.kind === 'group' ? kind.folder : row.kind === 'dir' ? row.path : parentOf(row.path))

  // A folder made in is opened, so what was made shows; the kind's own is the heading's row, which starts open.
  const reveal = (folder: string) => {
    const key = rowKey(PROJECT_ROOT, folder)
    if (folder !== kind.folder && !toggled.has(key)) toggle(key)
  }

  const make = (folder: string) =>
    void making.attempt(async () => {
      const name = untitledName(entriesAt(tree, folder).map((entry) => displayName(entry.name)))
      const path = joinPath(folder, `${name}.md`)
      await createDoc(PROJECT_ROOT, path, kind.newText)
      reveal(folder)
      tabs.openFile(PROJECT_ROOT, path)
    })

  const makeFolder = async (folder: string, name: string) => {
    if (/[/\\:]/.test(name) || name.startsWith('.')) throw new Error(`${name} cannot name a folder: use no slash, colon or leading dot.`)
    await createFolder(PROJECT_ROOT, joinPath(folder, name))
    reveal(folder)
  }

  const menuIn = (folder: string) =>
    menuOf(
      section(
        { id: 'new', label: kind.newLabel, icon: 'plus', onSelect: () => make(folder) },
        { id: 'new-folder', label: 'New Folder', icon: 'folder-open', onSelect: () => setFolderMadeIn(folder) },
      ),
    )

  const add = (
    <button
      type="button"
      className={`${ICON_BUTTON} ml-auto`}
      aria-label={kind.newLabel}
      title={kind.newLabel}
      disabled={making.busy}
      onClick={(event) => {
        event.stopPropagation()
        make(kind.folder)
      }}
      onKeyDown={(event) => event.stopPropagation()}
    >
      <Icon name="plus" size={12} />
    </button>
  )

  return (
    <>
      <ContextMenu label={kind.label} sections={menuIn(kind.folder)}>
        <div role="tree" aria-label={kind.label} className="flex max-h-1/3 shrink-0 flex-col gap-px overflow-y-auto">
          {flatten([tree], toggled).map((row) => (
            <TreeRow
              key={row.key}
              row={row}
              icon={kind.icon}
              dimmed={row.kind === 'file' && dimmed.includes(namedFileOf(kind, PROJECT_ROOT, row.path) ?? '')}
              selected={row.key === tabs.activeId}
              action={row.kind === 'group' && add}
              menu={menuIn(folderOf(row))}
              onActivate={() => (row.kind === 'file' ? tabs.openFile(row.root, row.path) : toggle(row.key))}
            />
          ))}
        </div>
      </ContextMenu>
      <Failure message={making.failure} className="px-pad text-xs" />
      {folderMadeIn !== null && (
        <TextPrompt
          title="New Folder"
          confirmLabel="Create Folder"
          placeholder="nightly"
          onSubmit={(name) => makeFolder(folderMadeIn, name)}
          onClose={() => setFolderMadeIn(null)}
        />
      )}
    </>
  )
}
