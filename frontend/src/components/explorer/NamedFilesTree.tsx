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

// What is to be deleted: one of the kind, or a folder of them.
interface Deleting {
  kind: 'file' | 'folder'
  name: string
  path: string
}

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
  const [deleting, setDeleting] = useState<Deleting | null>(null)

  // The folder a right click on a row makes in, and a drop on it moves to: the one it is, or the one a file is in; the heading's is the kind's own.
  const folderOf = (row: Row) => (row.kind === 'group' ? kind.folder : row.kind === 'dir' ? row.path : parentOf(row.path))

  // A folder made in is opened, so what was made shows; the kind's own is the heading's row.
  const reveal = (folder: string) => {
    const key = rowKey(PROJECT_ROOT, folder === kind.folder ? '' : folder)
    if (!toggled.has(key)) toggle(key)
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

  // Those with a run going that a delete takes: the one, or every one in the folder.
  const runningIn = ({ kind: deleted, name, path }: Deleting) =>
    running.filter((one) => (deleted === 'file' ? one === name : `${kind.folder}/${one}`.startsWith(`${path}/`)))

  const remove = async (target: Deleting) => {
    await Promise.all(runningIn(target).map(stop))
    await (target.kind === 'folder' ? files.removeFolder(PROJECT_ROOT, target.path) : files.remove(PROJECT_ROOT, target.path))
  }

  const describe = (target: Deleting) => {
    const stops = runningIn(target).length > 0
    if (target.kind === 'folder') return `${stops ? 'Stops the runs in it and deletes' : 'Deletes'} ${target.path} and everything in it.`
    return `${stops ? 'Stops its run and deletes' : 'Deletes'} ${target.path}.`
  }

  // What a row's menu deletes: the one of the kind it is, or its folder. The heading's row deletes nothing.
  const deletingOf = (row: Row): Deleting | null => {
    if (row.kind === 'dir') return { kind: 'folder', name: row.name, path: row.path }
    const name = row.kind === 'file' ? namedFileOf(kind, PROJECT_ROOT, row.path) : null
    return name === null ? null : { kind: 'file', name, path: row.path }
  }

  const menuIn = (folder: string, target: Deleting | null = null) =>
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
      section(target !== null && { id: 'delete', label: 'Delete', icon: 'trash', onSelect: () => setDeleting(target) }),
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
              menu={menuIn(folderOf(row), deletingOf(row))}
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
          description={describe(deleting)}
          confirmLabel={deleting.kind === 'folder' ? 'Delete Folder' : kind.deleteLabel}
          onDelete={() => remove(deleting)}
          onClose={() => setDeleting(null)}
        />
      )}
    </>
  )
}
