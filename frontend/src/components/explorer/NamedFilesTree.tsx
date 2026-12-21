'use client'

import { useState } from 'react'
import { ContextMenu } from '@/components/core/ContextMenu'
import { ICON_BUTTON_ANCHOR } from '@/components/core/IconButton'
import { Menu } from '@/components/core/Menu'
import { DeleteConfirm } from '@/components/dialog/DeleteConfirm'
import { TextPrompt } from '@/components/dialog/TextPrompt'
import { Failure } from '@/components/form/Failure'
import { Icon } from '@/components/icon/Icon'
import { useAttempt } from '@/hooks/core/useAttempt'
import { useDocFiles } from '@/hooks/doc/useDocFiles'
import { useFileMove } from '@/hooks/explorer/useFileMove'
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
  running: string[] // The names of those with a run going, which is kept under the name: one is stopped before it is deleted, and not moved.
  stop: (name: string) => Promise<unknown>
}

// The project's agents or its automations, over its files, in folders of their own. A new one is a file from the start, so it is saved and listed as every other is.
export function NamedFilesTree({ kind, dimmed = [], running, stop }: NamedFilesTreeProps) {
  const { project, roots } = useTree()
  const tabs = useTabs()
  const files = useDocFiles()
  const { toggled, toggle } = useToggled()
  const making = useAttempt()
  const [folderMadeIn, setFolderMadeIn] = useState<string | null>(null)
  const [deleting, setDeleting] = useState<{ name: string; path: string } | null>(null)

  // The folder a right click on a row makes in, and a drop on it moves to: the one it is, or the one a file is in; the heading's is the kind's own.
  const folderOf = (row: Row) => (row.kind === 'group' ? kind.folder : row.kind === 'dir' ? row.path : parentOf(row.path))

  // A folder made in is opened, so what was made shows; the kind's own is the heading's row, which starts open.
  const reveal = (folder: string) => {
    const key = rowKey(PROJECT_ROOT, folder)
    if (folder !== kind.folder && !toggled.has(key)) toggle(key)
  }

  const moveRefusalOf = (root: string, path: string) =>
    running.includes(namedFileOf(kind, root, path) ?? '') ? 'Stop it before moving it: its run is kept under its name.' : null
  const { dragPropsOf, failure: moveFailure } = useFileMove(folderOf, (_root, folder) => reveal(folder), moveRefusalOf)

  if (project === null) return null
  const tree = namedTreeOf(kind, roots)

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

  const remove = async ({ name, path }: { name: string; path: string }) => {
    if (running.includes(name)) await stop(name)
    await files.remove(PROJECT_ROOT, path)
  }

  // One of the kind a row is, to delete from its menu.
  const fileOf = (row: Row) => {
    const name = row.kind === 'file' ? namedFileOf(kind, PROJECT_ROOT, row.path) : null
    return name === null ? null : { name, path: row.path }
  }

  const menuIn = (folder: string, file: { name: string; path: string } | null = null) =>
    menuOf(
      section({
        id: 'new',
        label: 'New',
        icon: 'plus',
        sections: [
          section(
            { id: 'new-named-file', label: kind.newLabel, icon: kind.icon, onSelect: () => make(folder) },
            { id: 'new-folder', label: 'New Folder', icon: 'folder-open', onSelect: () => setFolderMadeIn(folder) },
          ),
        ],
      }),
      section(file !== null && { id: 'delete', label: 'Delete', icon: 'trash', onSelect: () => setDeleting(file) }),
    )

  const add = (
    <span className="ml-auto inline-flex" onClick={(event) => event.stopPropagation()} onKeyDown={(event) => event.stopPropagation()}>
      <Menu label={`New in ${kind.label}`} sections={menuIn(kind.folder)} align="end" anchorClass={ICON_BUTTON_ANCHOR}>
        <Icon name="plus" size={12} />
      </Menu>
    </span>
  )

  return (
    <>
      <ContextMenu label={kind.label} sections={menuIn(kind.folder)}>
        <div role="tree" aria-label={kind.label} className="flex max-h-1/3 shrink-0 flex-col gap-px overflow-y-auto">
          {flatten([tree], toggled).map((row) => (
            <TreeRow
              key={row.key}
              row={row}
              icon={null}
              groupIcon={kind.icon}
              dimmed={row.kind === 'file' && dimmed.includes(namedFileOf(kind, PROJECT_ROOT, row.path) ?? '')}
              selected={row.key === tabs.activeId}
              action={row.kind === 'group' && add}
              menu={menuIn(folderOf(row), fileOf(row))}
              drag={dragPropsOf(row)}
              onActivate={() => (row.kind === 'file' ? tabs.openFile(row.root, row.path) : toggle(row.key))}
            />
          ))}
        </div>
      </ContextMenu>
      <Failure message={making.failure ?? moveFailure} className="px-pad text-xs" />
      {folderMadeIn !== null && (
        <TextPrompt
          title="New Folder"
          confirmLabel="Create Folder"
          placeholder="nightly"
          onSubmit={(name) => makeFolder(folderMadeIn, name)}
          onClose={() => setFolderMadeIn(null)}
        />
      )}
      {deleting !== null && (
        <DeleteConfirm
          name={deleting.name}
          description={running.includes(deleting.name) ? `Stops its run and deletes ${deleting.path}.` : `Deletes ${deleting.path}.`}
          confirmLabel={kind.deleteLabel}
          onDelete={() => remove(deleting)}
          onClose={() => setDeleting(null)}
        />
      )}
    </>
  )
}
