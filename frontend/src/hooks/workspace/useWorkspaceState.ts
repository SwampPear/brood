'use client'

import { useState } from 'react'
import type { CreateKind, DocPath, DocRef, DocRoot, TreeEntry } from '@/types/Doc'
import { repoOf, repoRoot } from '@/types/Doc'
import type { Project } from '@/types/Project'
import type { Refusal } from '@/types/Refusal'
import { DUMMY_PROJECTS } from '@/utils/Dummy'
import { basename, isInsideFolder, joinPath, parentOf, rebasePath } from '@/utils/Path'
import { dirEntry, fileEntry, folderOf, insertEntry, isNameTaken, moveEntry, removeEntry, treeOf, untitledIn } from '@/utils/Tree'

const RECENT_LIMIT = 5

export function useWorkspaceState() {
  const [projects, setProjects] = useState<Project[]>(DUMMY_PROJECTS)
  const [activeName, setActiveName] = useState<string | null>(DUMMY_PROJECTS[0]?.name ?? null)
  // Most recently opened first.
  const [recentNames, setRecentNames] = useState<string[]>(() => DUMMY_PROJECTS.map((project) => project.name))
  const [current, setCurrent] = useState<DocRef | null>(null)
  const [renaming, setRenaming] = useState<DocRef | null>(null)

  const active = projects.find((project) => project.name === activeName) ?? null

  const entriesOf = (root: DocRoot): TreeEntry[] => active?.repos[repoOf(root)] ?? []

  function updateActiveProject(edit: (project: Project) => Project) {
    setProjects((all) => all.map((project) => (project.name === activeName ? edit(project) : project)))
  }

  function editTree(root: DocRoot, edit: (entries: TreeEntry[]) => TreeEntry[]) {
    const repo = repoOf(root)
    updateActiveProject((project) => ({ ...project, repos: { ...project.repos, [repo]: edit(project.repos[repo] ?? []) } }))
  }

  function relocate(root: DocRoot, from: DocPath, to: DocPath) {
    editTree(root, (tree) => moveEntry(tree, from, to))
    if (current?.root === root) setCurrent({ root, path: rebasePath(current.path, from, to) })
  }

  function switchTo(name: string | null) {
    setActiveName(name)
    if (name !== null) setRecentNames((names) => [name, ...names.filter((recent) => recent !== name)])
    setCurrent(null)
    setRenaming(null)
  }

  return {
    projects: projects.map(({ name }) => ({ name })),
    recentProjects: recentNames.slice(0, RECENT_LIMIT).map((name) => ({ name })),
    active,
    current,
    renaming,
    roots: Object.entries(active?.repos ?? {}).map(([name, entries]) => ({ root: repoRoot(name), label: name, entries })),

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
      if (!active) return
      let name = 'repo'
      for (let n = 2; name in active.repos; n++) name = `repo-${n}`
      updateActiveProject((project) => ({ ...project, repos: { ...project.repos, [name]: treeOf(['README.md']) } }))
    },

    removeRepo(root: DocRoot) {
      const repo = repoOf(root)
      updateActiveProject((project) => ({ ...project, repos: Object.fromEntries(Object.entries(project.repos).filter(([name]) => name !== repo)) }))
      if (current?.root === root) setCurrent(null)
    },

    switchTo,

    createProject(name: string): Refusal {
      if (!name) return 'A project needs a name.'
      if (projects.some((project) => project.name === name)) return `${name} already exists.`
      setProjects((all) => [...all, { name, repos: {} }])
      switchTo(name)
      return null
    },

    renameProject(from: string, to: string): Refusal {
      if (to === from) return null
      if (!to) return 'A project needs a name.'
      if (projects.some((project) => project.name === to)) return `${to} already exists.`
      setProjects((all) => all.map((project) => (project.name === from ? { ...project, name: to } : project)))
      setRecentNames((names) => names.map((name) => (name === from ? to : name)))
      if (activeName === from) setActiveName(to)
      return null
    },

    removeProject(name: string) {
      const rest = projects.filter((project) => project.name !== name)
      setProjects(rest)
      const recentRest = recentNames.filter((recent) => recent !== name)
      setRecentNames(recentRest)
      if (name === activeName) switchTo(recentRest[0] ?? null)
    },
  }
}
