'use client'

import { useState } from 'react'
import { ContextMenu } from '@/components/core/ContextMenu'
import { DeleteConfirm } from '@/components/dialog/DeleteConfirm'
import { TextPrompt } from '@/components/dialog/TextPrompt'
import { Failure } from '@/components/form/Failure'
import { useExtensions } from '@/hooks/extensions/useExtensions'
import { useDocFiles } from '@/hooks/doc/useDocFiles'
import { useTabs } from '@/hooks/tabs/useTabs'
import { useFileMove } from '@/hooks/explorer/useFileMove'
import { useToggled } from '@/hooks/explorer/useToggled'
import { useTree } from '@/hooks/explorer/useTree'
import type { NewFileType } from '@/types/Extension'
import type { MenuAction, MenuSection } from '@/types/Menu'
import { PROJECT_ROOT, type TreeRoot } from '@/types/Tree'
import { AGENT_FILES } from '@/utils/agents/Agents'
import { AUTOMATION_FILES } from '@/utils/automations/Automations'
import { menuOf, section } from '@/utils/core/Menus'
import { joinPath, parentOf } from '@/utils/core/Path'
import { createDoc, createFolder } from '@/utils/doc/Docs'
import { newFileTypesOf, withExtension } from '@/utils/extensions/FileHandlers'
import { createRepo } from '@/utils/explorer/Repos'
import { withoutNamed } from '@/utils/explorer/NamedFiles'
import { flatten, rowKey, type Row } from '@/utils/explorer/Rows'
import { iconFor } from '@/utils/file/Files'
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
  const fileTypes = newFileTypesOf(useExtensions().data ?? [])
  const files = useDocFiles()
  const [making, setMaking] = useState<Making | null>(null)
  const [deleting, setDeleting] = useState<{ root: string; path: string; name: string; kind: 'file' | 'folder' } | null>(null)

  // Where a right click on a row makes something: beside a file, in a folder, or at the top of a root. A repository's row holds its checkouts, not files.
  const placeOf = (row: Row): Place | null => {
    if (row.kind === 'file') return { root: row.root, folder: parentOf(row.path) }
    if (row.kind === 'group' && roots.find((tree) => tree.root === row.root)?.branch !== null) return null
    return { root: row.root, folder: row.path }
  }

  // Everything a right click makes sits under New; only the general sidebar menu offers a repo.
  const menuOfPlace = (place: Place | null, general = false, row?: Row): MenuSection[] => {
    const newRepo: MenuAction = { id: 'new-repo', label: 'New Repo', icon: 'plus', onSelect: () => setMaking({ kind: 'repo' }) }
    if (place === null) return []
    if (general)
      return menuOf(
        section({ id: 'new', label: 'New', icon: 'plus', sections: [section(newRepo)] }),
      )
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
        ),
      }),
      section(
        (row?.kind === 'file' || row?.kind === 'dir') && {
          id: 'delete',
          label: 'Delete',
          icon: 'trash',
          onSelect: () => setDeleting({ root: row.root, path: row.path, name: row.name, kind: row.kind === 'dir' ? 'folder' : 'file' }),
        },
      ),
    )
  }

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

  function activate(row: Row) {
    if (row.kind === 'file') tabs.openFile(row.root, row.path)
    else if (row.kind === 'checkout' && row.root !== tabs.checkout) {
      tabs.chooseCheckout(row.root)
      if (toggled.has(row.key)) toggle(row.key) // Closed when it was last on show, and opened by being chosen.
    } else toggle(row.key)
  }

  return (
    <>
      <Failure message={moveFailure ?? error} className="px-pad text-xs" />
      <ContextMenu label="Files" sections={project === null ? [] : menuOfPlace(TOP, true)}>
        <div role="tree" aria-label="Files" className="flex min-h-0 flex-1 flex-col gap-px overflow-y-auto">
          {flatten(roots.map(filesOf), toggled, tabs.checkout).map((row) => (
            <TreeRow
              key={row.key}
              row={row}
              groupIcon={row.kind === 'group' ? (row.root === PROJECT_ROOT ? 'folder-open' : 'repo') : undefined}
              selected={row.key === tabs.activeId}
              menu={menuOfPlace(placeOf(row), false, row)}
              drag={dragPropsOf(row)}
              onActivate={() => activate(row)}
            />
          ))}
        </div>
      </ContextMenu>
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
      {deleting !== null && (
        <DeleteConfirm
          name={deleting.name}
          description={deleting.kind === 'folder' ? `Deletes ${deleting.path} and everything in it.` : `Deletes ${deleting.path}.`}
          confirmLabel="Delete"
          onDelete={() => (deleting.kind === 'folder' ? files.removeFolder(deleting.root, deleting.path) : files.remove(deleting.root, deleting.path))}
          onClose={() => setDeleting(null)}
        />
      )}
    </>
  )
}
