'use client'

import { useState } from 'react'
import { DUMMY_REPOS } from '@/fs/Dummy'
import { dirEntry, fileEntry, folderOf, insertEntry, isNameTaken, moveEntry, removeEntry, treeOf, untitledIn } from '@/fs/Tree'
import { basename, isInsideFolder, joinPath, parentOf, rebasePath } from '@/Path'
import { repoOf, repoRoot, type CreateKind, type DocPath, type DocRef, type DocRoot, type TreeEntry } from '@/types/Doc'
import type { Refusal } from '@/types/Refusal'

export function useWorkspaceState() {
  const [repos, setRepos] = useState<Record<string, TreeEntry[]>>(DUMMY_REPOS)
  const [current, setCurrent] = useState<DocRef | null>(null)
  const [renaming, setRenaming] = useState<DocRef | null>(null)

  const entriesOf = (root: DocRoot) => repos[repoOf(root)] ?? []

  function editTree(root: DocRoot, edit: (entries: TreeEntry[]) => TreeEntry[]) {
    const repo = repoOf(root)
    setRepos((all) => ({ ...all, [repo]: edit(all[repo] ?? []) }))
  }

  function relocate(root: DocRoot, from: DocPath, to: DocPath) {
    editTree(root, (tree) => moveEntry(tree, from, to))
    if (current?.root === root) setCurrent({ root, path: rebasePath(current.path, from, to) })
  }

  return {
    current,
    renaming,
    roots: Object.entries(repos).map(([name, entries]) => ({ root: repoRoot(name), label: name, entries })),

    open: setCurrent,
    startRename: setRenaming,
    isTaken: (root: DocRoot, path: DocPath) => isNameTaken(entriesOf(root), path),

    create(kind: CreateKind, at: DocRef) {
      const entries = entriesOf(at.root)
      const path = untitledIn(entries, folderOf(entries, at.path), kind === 'note' ? '.md' : '')
      editTree(at.root, (tree) => insertEntry(tree, kind === 'folder' ? dirEntry(path) : fileEntry(path)))
      setRenaming({ root: at.root, path })
    },

    rename(ref: DocRef, name: string | null): Refusal {
      if (name === null || name === basename(ref.path)) {
        setRenaming(null)
        return null
      }
      if (name.includes('/')) return 'A name cannot hold a slash.'
      const to = joinPath(parentOf(ref.path), name)
      if (isNameTaken(entriesOf(ref.root), to)) return `${name} is already here.`
      setRenaming(null)
      relocate(ref.root, ref.path, to)
      return null
    },

    move: relocate,

    remove(ref: DocRef) {
      editTree(ref.root, (tree) => removeEntry(tree, ref.path))
      if (current?.root === ref.root && (current.path === ref.path || isInsideFolder(current.path, ref.path))) setCurrent(null)
    },

    createRepo() {
      let name = 'repo'
      for (let n = 2; name in repos; n++) name = `repo-${n}`
      setRepos((all) => ({ ...all, [name]: treeOf(['README.md']) }))
    },

    removeRepo(root: DocRoot) {
      const repo = repoOf(root)
      setRepos((all) => Object.fromEntries(Object.entries(all).filter(([name]) => name !== repo)))
      if (current?.root === root) setCurrent(null)
    },
  }
}
