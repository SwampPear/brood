'use client'

import { useState } from 'react'
import { ContextMenu } from '@/components/core/ContextMenu'
import { OptionsMenu } from '@/components/core/OptionsMenu'
import { DeleteConfirm } from '@/components/dialog/DeleteConfirm'
import { TextPrompt } from '@/components/dialog/TextPrompt'
import { Failure } from '@/components/form/Failure'
import { useAttempt } from '@/hooks/core/useAttempt'
import { useDocFiles } from '@/hooks/doc/useDocFiles'
import { useExtensions } from '@/hooks/extensions/useExtensions'
import { useTabs } from '@/hooks/tabs/useTabs'
import { useFileMove } from '@/hooks/explorer/useFileMove'
import { useToggled } from '@/hooks/explorer/useToggled'
import { useTree } from '@/hooks/explorer/useTree'
import { usePanels } from '@/hooks/terminal/usePanels'
import type { NewFileType } from '@/types/Extension'
import type { MenuAction, MenuSection } from '@/types/Menu'
import { PROJECT_ROOT, type TreeRoot } from '@/types/Tree'
import { AGENT_FILES } from '@/utils/agents/Agents'
import { AUTOMATION_FILES } from '@/utils/automations/Automations'
import { menuOf, section } from '@/utils/core/Menus'
import { joinPath, parentOf } from '@/utils/core/Path'
import { createDoc, createFolder } from '@/utils/doc/Docs'
import { newFileTypesOf, withExtension } from '@/utils/extensions/FileHandlers'
import { deleteWorktree } from '@/utils/explorer/Branches'
import { createRepo } from '@/utils/explorer/Repos'
import { isOwnWorktree } from '@/utils/explorer/Roots'
import { withoutNamed } from '@/utils/explorer/NamedFiles'
import { flatten, rowKey, type Row } from '@/utils/explorer/Rows'
import { displayName, iconFor } from '@/utils/file/Files'
import { NewRepoDialog } from './NewRepoDialog'
import { TreeRow } from './TreeRow'

// The folder a new file or folder goes in.
interface Place {
  root: string
  folder: string // Empty at the top of the root.
}

type Making = { kind: 'file'; place: Place; type?: NewFileType } | { kind: 'folder'; place: Place } | { kind: 'repo' }

const TOP: Place = { root: PROJECT_ROOT, folder: '' }

// The rest of the files: the agents and the automations are listed over them.
const filesOf = (tree: TreeRoot) => withoutNamed(AGENT_FILES, withoutNamed(AUTOMATION_FILES, tree))

export function Tree() {
  const { project, roots, error } = useTree()
  const { toggled, toggle } = useToggled()
  const tabs = useTabs()
  const panels = usePanels()
  const fileTypes = newFileTypesOf(useExtensions().data ?? [])
  const files = useDocFiles()
  const deleting = useAttempt()
  const [making, setMaking] = useState<Making | null>(null)
  const [deletingRow, setDeletingRow] = useState<Row | null>(null)

  // Where a right click on a row makes something: beside a file, in a folder, or at the top of a root. A repository's row holds its checkouts, not files.
  const placeOf = (row: Row): Place | null => {
    if (row.kind === 'file') return { root: row.root, folder: parentOf(row.path) }
    if (row.kind === 'group' && roots.find((tree) => tree.root === row.root)?.branch !== null) return null
    return { root: row.root, folder: row.path }
  }

  // Everything a right click makes sits under New, so the menu stays one entry long; a repository's row makes only a repo, so it gets that one entry.
  const menuOfPlace = (place: Place | null): MenuSection[] => {
    const newRepo: MenuAction = { id: 'new-repo', label: 'New Repo', icon: 'plus', onSelect: () => setMaking({ kind: 'repo' }) }
    if (place === null) return menuOf(section(newRepo))
    return menuOf(
      section({
        id: 'new',
        label: 'New',
        icon: 'plus',
        sections: menuOf(
          section(
            { id: 'new-file', label: 'New File', icon: 'file', onSelect: () => setMaking({ kind: 'file', place }) },
            { id: 'new-folder', label: 'New Folder', icon: 'folder-open', onSelect: () => setMaking({ kind: 'folder', place }) },
            fileTypes.length > 0 && {
              id: 'new-from-extension',
              label: 'New From Extension',
              icon: 'puzzle',
              sections: [
                section(
                  ...fileTypes.map((type) => ({
                    id: `new-${type.extension}`,
                    label: type.label,
                    icon: iconFor(`new.${type.extension}`),
                    onSelect: () => setMaking({ kind: 'file', place, type }),
                  })),
                ),
              ],
            },
          ),
          section(newRepo),
        ),
      }),
    )
  }

  // A file or a folder can be deleted, and a worktree's checkout; no other root can.
  const menuOfRow = (row: Row): MenuSection[] => [
    ...menuOfPlace(placeOf(row)),
    ...menuOf(
      section(
        (row.kind === 'file' || row.kind === 'dir') && { id: 'delete', label: 'Delete', icon: 'trash', onSelect: () => setDeletingRow(row) },
        deleteWorktreeOf(row),
      ),
    ),
  ]

  // The folder or root made in is opened, so what was made shows: a folder starts closed and a root open, so each is open when toggled the other way.
  const reveal = ({ root, folder }: Place) => {
    const key = rowKey(root, folder)
    if (toggled.has(key) === (folder === '')) toggle(key)
  }

  const { dragPropsOf, failure: moveFailure } = useFileMove(
    (row) => placeOf(row)?.folder ?? null,
    (root, folder) => reveal({ root, folder }),
  )

  const makeFile = async (place: Place, name: string, type?: NewFileType) => {
    const path = joinPath(place.folder, type ? withExtension(name, type.extension) : name)
    await createDoc(place.root, path, '')
    reveal(place)
    tabs.openFile(place.root, path)
  }

  const makeFolder = async (place: Place, name: string) => {
    await createFolder(place.root, joinPath(place.folder, name))
    reveal(place)
  }

  const remove = (root: string) =>
    void deleting.attempt(async () => {
      if (project === null) return
      await deleteWorktree(project, root)
      tabs.checkoutDeleted(root)
      panels.checkoutDeleted(root)
    })

  // Not confirmed: git refuses a worktree with changes in it, and the branch is kept.
  const deleteWorktreeOf = (row: Row): MenuAction | false =>
    row.kind === 'checkout' &&
    isOwnWorktree(row.root) && { id: 'delete-worktree', label: 'Delete Worktree', icon: 'trash', onSelect: () => remove(row.root) }

  const optionsOf = (row: Row) => {
    const worktreeDeletion = deleteWorktreeOf(row)
    return (
      worktreeDeletion && (
        <span className="ml-auto flex" onClick={(event) => event.stopPropagation()} onKeyDown={(event) => event.stopPropagation()}>
          <OptionsMenu label={`Options for ${row.name}`} sections={menuOf(section(worktreeDeletion))} />
        </span>
      )
    )
  }

  function activate(row: Row) {
    if (row.kind === 'file') tabs.openFile(row.root, row.path)
    else if (row.kind === 'checkout' && row.root !== tabs.checkout) {
      tabs.chooseCheckout(row.root)
      if (toggled.has(row.key)) toggle(row.key) // Closed when it was last on show, and opened by being chosen.
    } else toggle(row.key)
  }

  return (
    <>
      <Failure message={deleting.failure ?? moveFailure ?? error} className="px-pad text-xs" />
      <ContextMenu label="Files" sections={project === null ? [] : menuOfPlace(TOP)}>
        <div role="tree" aria-label="Files" className="flex min-h-0 flex-1 flex-col gap-px overflow-y-auto">
          {flatten(roots.map(filesOf), toggled, tabs.checkout).map((row) => (
            <TreeRow
              key={row.key}
              row={row}
              selected={row.key === tabs.activeId}
              action={optionsOf(row)}
              menu={menuOfRow(row)}
              drag={dragPropsOf(row)}
              onActivate={() => activate(row)}
            />
          ))}
        </div>
      </ContextMenu>
      {deletingRow !== null && (
        <DeleteConfirm
          name={deletingRow.kind === 'file' ? displayName(deletingRow.name) : deletingRow.name}
          description={deletingRow.kind === 'file' ? `Deletes ${deletingRow.path}.` : `Deletes ${deletingRow.path} and everything in it.`}
          confirmLabel={deletingRow.kind === 'file' ? 'Delete File' : 'Delete Folder'}
          onDelete={() =>
            deletingRow.kind === 'file' ? files.remove(deletingRow.root, deletingRow.path) : files.removeFolder(deletingRow.root, deletingRow.path)
          }
          onClose={() => setDeletingRow(null)}
        />
      )}
      {making?.kind === 'repo' && project !== null && (
        <NewRepoDialog onSubmit={(repo) => createRepo(project, repo)} onClose={() => setMaking(null)} />
      )}
      {making?.kind === 'file' && (
        <TextPrompt
          title={making.type ? `New ${making.type.label}` : 'New File'}
          confirmLabel={making.type ? `Create ${making.type.label}` : 'Create File'}
          placeholder={making.type ? 'roadmap' : 'notes.md'}
          onSubmit={(name) => makeFile(making.place, name, making.type)}
          onClose={() => setMaking(null)}
        />
      )}
      {making?.kind === 'folder' && (
        <TextPrompt
          title="New Folder"
          confirmLabel="Create Folder"
          placeholder="plans"
          onSubmit={(name) => makeFolder(making.place, name)}
          onClose={() => setMaking(null)}
        />
      )}
    </>
  )
}
