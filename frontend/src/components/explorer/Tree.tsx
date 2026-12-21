'use client'

import { useState } from 'react'
import { ContextMenu } from '@/components/core/ContextMenu'
import { DeleteConfirm } from '@/components/dialog/DeleteConfirm'
import { Failure } from '@/components/form/Failure'
import { useAttempt } from '@/hooks/core/useAttempt'
import { useExtensions } from '@/hooks/extensions/useExtensions'
import { useDocFiles } from '@/hooks/doc/useDocFiles'
import { useTabs } from '@/hooks/tabs/useTabs'
import { useFileMove } from '@/hooks/explorer/useFileMove'
import { useRenaming } from '@/hooks/explorer/useRenaming'
import { useToggled } from '@/hooks/explorer/useToggled'
import { useTree } from '@/hooks/explorer/useTree'
import type { MenuAction, MenuSection } from '@/types/Menu'
import { PROJECT_ROOT, type TreeRoot } from '@/types/Tree'
import { AGENT_FILES } from '@/utils/agents/Agents'
import { AUTOMATION_FILES } from '@/utils/automations/Automations'
import { menuOf, section } from '@/utils/core/Menus'
import { joinPath, parentOf } from '@/utils/core/Path'
import { createDoc, createFolder } from '@/utils/doc/Docs'
import { newFileTypesOf, withExtension } from '@/utils/extensions/FileHandlers'
import { createRepo } from '@/utils/explorer/Repos'
import { entriesAt, untitledName, withoutNamed } from '@/utils/explorer/NamedFiles'
import { repoOf } from '@/utils/explorer/Roots'
import { flatten, rowKey, type Row } from '@/utils/explorer/Rows'
import { iconFor, stemOf } from '@/utils/file/Files'
import { DeleteRepoDialog } from './DeleteRepoDialog'
import { NewRepoDialog } from './NewRepoDialog'
import { TreeRow } from './TreeRow'

// The folder a new file or folder goes in.
interface Place {
  root: string
  folder: string // Empty at the top of the root.
}

interface Deleting {
  root: string
  path: string
  name: string
  kind: 'file' | 'folder'
}

const TOP: Place = { root: PROJECT_ROOT, folder: '' }

// The rest of the files: the agents and the automations are listed over them.
const filesOf = (tree: TreeRoot) => withoutNamed(AGENT_FILES, withoutNamed(AUTOMATION_FILES, tree))

// Whether a path is the agents' or the automations' folder, or in it. Only those are confirmed before they are deleted.
const isOfNamed = (root: string, path: string) =>
  root === PROJECT_ROOT && [AGENT_FILES, AUTOMATION_FILES].some(({ folder }) => path === folder || path.startsWith(`${folder}/`))

export function Tree() {
  const { project, roots, error } = useTree()
  const { toggled, toggle, moved } = useToggled()
  const { renamingOf, start } = useRenaming(moved)
  const tabs = useTabs()
  const fileTypes = newFileTypesOf(useExtensions().data ?? [])
  const files = useDocFiles()
  const [makingRepo, setMakingRepo] = useState(false)
  const [deletingRepo, setDeletingRepo] = useState<string | null>(null)
  const [deleting, setDeleting] = useState<Deleting | null>(null)
  const work = useAttempt()

  const remove = ({ root, path, kind }: Deleting) => (kind === 'folder' ? files.removeFolder(root, path) : files.remove(root, path))

  const askToRemove = (target: Deleting) => {
    if (isOfNamed(target.root, target.path)) setDeleting(target)
    else void work.attempt(() => remove(target))
  }

  // Where a right click on a row makes something: beside a file, in a folder, or at the top of a root. A repository's row holds its checkouts, not files.
  const placeOf = (row: Row): Place | null => {
    if (row.kind === 'file') return { root: row.root, folder: parentOf(row.path) }
    if (row.kind === 'group' && roots.find((tree) => tree.root === row.root)?.branch !== null) return null
    return { root: row.root, folder: row.path }
  }

  // A repo's own row, a repository's or a plain folder's, deletes the repo.
  const deleteRepoIn = (row?: Row) => {
    const repo = row?.kind === 'group' ? repoOf(row.root) : null
    return section(repo !== null && { id: 'delete-repo', label: 'Delete Repo', icon: 'trash', onSelect: () => setDeletingRepo(repo) })
  }

  // Everything a right click makes sits under New; only the general sidebar menu offers a repo.
  const menuOfPlace = (place: Place | null, general = false, row?: Row): MenuSection[] => {
    const newRepo: MenuAction = { id: 'new-repo', label: 'New Repo', icon: 'plus', onSelect: () => setMakingRepo(true) }
    if (place === null) return menuOf(deleteRepoIn(row))
    if (general) return menuOf(section({ id: 'new', label: 'New', icon: 'plus', sections: [section(newRepo)] }))
    return menuOf(
      section({
        id: 'new',
        label: 'New',
        icon: 'plus',
        sections: menuOf(
          section(
            { id: 'new-file', label: 'New File', icon: 'file', onSelect: () => makeFile(place) },
            { id: 'new-folder', label: 'New Folder', icon: 'folder-open', onSelect: () => makeFolder(place) },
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
                    onSelect: () => makeFile(place, type.extension),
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
          onSelect: () => askToRemove({ root: row.root, path: row.path, name: row.name, kind: row.kind === 'dir' ? 'folder' : 'file' }),
        },
      ),
      deleteRepoIn(row),
    )
  }

  // The folder or root made in is opened, so what was made shows.
  const reveal = ({ root, folder }: Place) => {
    const key = rowKey(root, folder)
    if (!toggled.has(key)) toggle(key)
  }

  const { dragPropsOf, failure: moveFailure } = useFileMove(
    (row) => placeOf(row)?.folder ?? null,
    (root, folder) => reveal({ root, folder }),
  )

  // A free name in a folder, whatever the extension of the one that has it.
  const freeNameIn = ({ root, folder }: Place) => {
    const tree = roots.find((one) => one.root === root)
    return untitledName(tree ? entriesAt(tree, folder).map((entry) => stemOf(entry.name)) : [])
  }

  // What is made is named at once, and its name is then typed over in its row.
  const makeFile = (place: Place, extension = 'md') =>
    void work.attempt(async () => {
      const path = joinPath(place.folder, withExtension(freeNameIn(place), extension))
      await createDoc(place.root, path, '')
      reveal(place)
      tabs.openFile(place.root, path)
      start(place.root, path)
    })

  const makeFolder = (place: Place) =>
    void work.attempt(async () => {
      const path = joinPath(place.folder, freeNameIn(place))
      await createFolder(place.root, path)
      reveal(place)
      start(place.root, path)
    })

  // The agents' and the automations' folders are renamed in their own lists, which know what is running.
  const isRenamable = (row: Row) => row.kind === 'file' || (row.kind === 'dir' && !isOfNamed(row.root, row.path))

  function activate(row: Row) {
    if (row.kind === 'file') tabs.openFile(row.root, row.path)
    else if (row.kind === 'checkout' && row.root !== tabs.checkout) {
      tabs.chooseCheckout(row.root)
      if (!toggled.has(row.key)) toggle(row.key) // Opened by being chosen.
    } else toggle(row.key)
  }

  return (
    <>
      <Failure message={work.failure ?? moveFailure ?? error} className="px-pad text-xs" />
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
              renaming={isRenamable(row) ? renamingOf(row) : null}
              onActivate={() => activate(row)}
            />
          ))}
        </div>
      </ContextMenu>
      {makingRepo && project !== null && <NewRepoDialog onSubmit={(repo) => createRepo(project, repo)} onClose={() => setMakingRepo(false)} />}
      {deletingRepo !== null && project !== null && <DeleteRepoDialog project={project} repo={deletingRepo} onClose={() => setDeletingRepo(null)} />}
      {deleting !== null && (
        <DeleteConfirm
          name={deleting.name}
          description={deleting.kind === 'folder' ? `Deletes ${deleting.path} and everything in it.` : `Deletes ${deleting.path}.`}
          confirmLabel="Delete"
          onDelete={() => remove(deleting)}
          onClose={() => setDeleting(null)}
        />
      )}
    </>
  )
}
