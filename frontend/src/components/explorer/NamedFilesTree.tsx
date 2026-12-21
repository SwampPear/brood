'use client'

import { useState } from 'react'
import { ContextMenu } from '@/components/core/ContextMenu'
import { DeleteConfirm } from '@/components/dialog/DeleteConfirm'
import { Failure } from '@/components/form/Failure'
import { useAttempt } from '@/hooks/core/useAttempt'
import { useDocFiles } from '@/hooks/doc/useDocFiles'
import { useFileMove } from '@/hooks/explorer/useFileMove'
import { useNewNamedFile } from '@/hooks/explorer/useNewNamedFile'
import { useRenaming } from '@/hooks/explorer/useRenaming'
import { useToggled } from '@/hooks/explorer/useToggled'
import { useTree } from '@/hooks/explorer/useTree'
import { useTabs } from '@/hooks/tabs/useTabs'
import type { NamedFiles } from '@/types/NamedFiles'
import { PROJECT_ROOT } from '@/types/Tree'
import { menuOf, section } from '@/utils/core/Menus'
import { joinPath, parentOf } from '@/utils/core/Path'
import { createFolder } from '@/utils/doc/Docs'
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
  page?: { onShow: boolean; open: () => void } // One of them all, which the heading opens with its list; a click once it is on show opens and closes the list.
}

// The project's agents or its automations, over its files, in folders of their own. A new one is a file from the start, so it is saved and listed as every other is.
export function NamedFilesTree({ kind, dimmed = [], running, stop, page }: NamedFilesTreeProps) {
  const { project, roots } = useTree()
  const tabs = useTabs()
  const files = useDocFiles()
  const { toggled, toggle, moved } = useToggled()
  const { renamingOf, start } = useRenaming(moved)
  const making = useAttempt()
  const [deleting, setDeleting] = useState<Deleting | null>(null)

  // The folder a right click on a row makes in, and a drop on it moves to: the one it is, or the one a file is in; the heading's is the kind's own.
  const folderOf = (row: Row) => (row.kind === 'group' ? kind.folder : row.kind === 'dir' ? row.path : parentOf(row.path))

  // A folder made in is opened, so what was made shows; the kind's own is the heading's row.
  const reveal = (folder: string) => {
    const key = rowKey(PROJECT_ROOT, folder === kind.folder ? '' : folder)
    if (!toggled.has(key)) toggle(key)
  }

  const newFile = useNewNamedFile(kind, (folder, path) => {
    reveal(folder)
    start(PROJECT_ROOT, path)
  })

  const moveRefusalOf = (root: string, path: string) =>
    running.includes(namedFileOf(kind, root, path) ?? '') ? 'Stop it before moving it: its run is kept under its name.' : null
  const { dragPropsOf, failure: moveFailure } = useFileMove(folderOf, (_root, folder) => reveal(folder), moveRefusalOf)

  if (project === null) return null
  const tree = namedTreeOf(kind, roots)

  const freeNameIn = (folder: string) => untitledName(entriesAt(tree, folder).map((entry) => displayName(entry.name)))

  // What is made is named at once, and its name is then typed over in its row.
  const makeFolder = (folder: string) =>
    void making.attempt(async () => {
      const path = joinPath(folder, freeNameIn(folder))
      await createFolder(PROJECT_ROOT, path)
      reveal(folder)
      start(PROJECT_ROOT, path)
    })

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

  // One is named without its .md, as its page is. Neither it nor a folder it is in is renamed under a run, which is kept under its name.
  const renamingIn = (row: Row) => {
    const target = deletingOf(row)
    if (target === null) return null
    return renamingOf(row, displayName(row.name), (typed) => {
      if (runningIn(target).length > 0) throw new Error('Stop it before renaming it: its run is kept under its name.')
      if (typed.startsWith('.') || typed.includes(':')) throw new Error(`${typed} cannot be a name here: use no colon or leading dot.`)
      return row.kind === 'file' ? `${typed}.md` : typed
    })
  }

  const activate = (row: Row) => {
    if (row.kind === 'file') tabs.openFile(row.root, row.path)
    else if (row.kind === 'group' && page && !page.onShow) {
      page.open()
      reveal(kind.folder)
    } else toggle(row.key)
  }

  const menuIn = (folder: string, target: Deleting | null = null) =>
    menuOf(
      section({
        id: 'new',
        label: 'New',
        icon: 'plus',
        sections: [
          section(
            { id: 'new-named-file', label: kind.newLabel, icon: kind.icon, onSelect: () => newFile.make(folder) },
            { id: 'new-folder', label: 'New Folder', icon: 'folder-open', onSelect: () => makeFolder(folder) },
          ),
        ],
      }),
      section(target !== null && { id: 'delete', label: 'Delete', icon: 'trash', onSelect: () => setDeleting(target) }),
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
              selected={row.kind === 'group' && page ? page.onShow : row.key === tabs.activeId}
              menu={menuIn(folderOf(row), deletingOf(row))}
              drag={dragPropsOf(row)}
              renaming={renamingIn(row)}
              onActivate={() => activate(row)}
            />
          ))}
        </div>
      </ContextMenu>
      <Failure message={newFile.failure ?? making.failure ?? moveFailure} className="px-pad text-xs" />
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
