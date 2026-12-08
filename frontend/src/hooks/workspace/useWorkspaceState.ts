'use client'

import { useEffect, useRef, useState } from 'react'
import { broodApi, refusalOf } from '@/api/BroodApi'
import type { AgentInfo } from '@/types/Agent'
import type { Config } from '@/types/Config'
import {
  repoOf,
  type CreateKind,
  type DocChange,
  type DocPath,
  type DocTreeChange,
  type DocRef,
  type DocRoot,
  type TreeEntry,
  type TreeRoot,
} from '@/types/Doc'
import type { Profile } from '@/types/Profile'
import type { Project, ProjectChange } from '@/types/Project'
import type { Refusal } from '@/types/Refusal'
import type { RepoCreate } from '@/types/Repo'
import { OPAL_HUES } from '@/utils/Opal'
import { basename, joinPath, parentOf } from '@/utils/Path'
import { folderOf, isNameTaken, untitledIn } from '@/utils/Tree'

const RECENT_LIMIT = 5

// Changes heard from disk inside this window are read once.
const TREE_RELOAD_MS = 60

const EMPTY_CONFIG: Config = { profile: null, project: null, recentProjects: [] }

function unusedColor(profiles: Profile[]) {
  const used = new Set(profiles.map((profile) => profile.color))
  return OPAL_HUES.find((hue) => !used.has(hue)) ?? OPAL_HUES[profiles.length % OPAL_HUES.length]
}

export function useWorkspaceState() {
  const [config, setConfig] = useState<Config>(EMPTY_CONFIG)
  const [profiles, setProfiles] = useState<Profile[]>([])
  const [projects, setProjects] = useState<Project[]>([])
  const [roots, setRoots] = useState<TreeRoot[]>([])
  const [agents, setAgents] = useState<AgentInfo[]>([])
  const [renaming, setRenaming] = useState<DocRef | null>(null)
  // What went wrong that nobody asked to be told about in a field: the server down, or an answer that was not a refusal.
  const [failure, setFailure] = useState<string | null>(null)
  const [loaded, setLoaded] = useState(false)
  // The last project renamed or deleted, for state filed under project names to follow.
  const [projectChange, setProjectChange] = useState<ProjectChange | null>(null)
  // The last document moved or deleted, for open tabs to follow.
  const [docChange, setDocChange] = useState<DocChange | null>(null)

  const entriesOf = (root: DocRoot): TreeEntry[] => roots.find((tree) => tree.root === root)?.entries ?? []

  function reportFailure(error: unknown) {
    setFailure(error instanceof Error ? error.message : String(error))
  }

  // Reads of the tree are numbered, and one that answers after a later one began is dropped: it can lack a path the later one has, such as a document just renamed.
  const treeReads = useRef(0)
  const loadTree = async () => {
    const read = ++treeReads.current
    const next = await broodApi.tree()
    if (read === treeReads.current) setRoots(next)
  }

  async function applyConfig(next: Config) {
    if (next.project !== config.project) setRenaming(null)
    setConfig(next)
    const read = ++treeReads.current
    const [nextProjects, nextRoots] = await Promise.all([broodApi.projects(), broodApi.tree()])
    setProjects(nextProjects)
    if (read === treeReads.current) setRoots(nextRoots)
  }

  useEffect(() => {
    // An open project whose folder went away is reported rather than stopping the load, so its settings can still remove it.
    const tree = broodApi.tree().catch((error) => {
      reportFailure(error)
      return []
    })
    Promise.all([broodApi.config(), broodApi.profiles(), broodApi.projects(), tree, broodApi.agents()])
      .then(([loadedConfig, loadedProfiles, loadedProjects, loadedRoots, loadedAgents]) => {
        setConfig(loadedConfig)
        setProfiles(loadedProfiles)
        setProjects(loadedProjects)
        setRoots(loadedRoots)
        setAgents(loadedAgents)
        setLoaded(true)
      })
      .catch(reportFailure)
  }, [])

  useEffect(() => {
    let pending: ReturnType<typeof setTimeout> | null = null
    let hasBeenLive = false
    const reloadTree = () => {
      pending ??= setTimeout(() => {
        pending = null
        loadTree().catch(reportFailure)
      }, TREE_RELOAD_MS)
    }
    // Anything may have changed while the socket was away, the open project included.
    const reloadEverything = () => {
      const read = ++treeReads.current
      return Promise.all([broodApi.config(), broodApi.projects(), broodApi.tree()])
        .then(([nextConfig, nextProjects, nextRoots]) => {
          setConfig(nextConfig)
          setProjects(nextProjects)
          if (read === treeReads.current) setRoots(nextRoots)
        })
        .catch(reportFailure)
    }
    const connection = broodApi.events({
      onMessage: (event) => event.type === 'tree' && reloadTree(),
      onLive: (live) => {
        if (live && hasBeenLive) reloadEverything()
        hasBeenLive ||= live
      },
      onClosedForGood: () => {},
    })
    return () => {
      connection.close()
      if (pending) clearTimeout(pending)
    }
  }, [])

  const run = (work: Promise<unknown>): Promise<boolean> =>
    work.then(
      () => {
        setFailure(null)
        return true
      },
      (error) => {
        reportFailure(error)
        return false
      },
    )

  // The project is read before the request, since another may open while it is out.
  const reportDocChange = (project: string | null, change: DocTreeChange) => project !== null && setDocChange({ ...change, project })

  async function moveOnServer(root: DocRoot, from: DocPath, to: DocPath) {
    const project = config.project
    await broodApi.moveDoc(root, from, to)
    reportDocChange(project, { kind: 'moved', root, from, to })
    await loadTree()
  }

  const profile = profiles.find((known) => known.name === config.profile) ?? null

  return {
    loaded,
    failure,
    agents,
    profiles,
    profile,
    switchProfile: (name: string) => run(broodApi.openProfile(name).then(setConfig)),

    createProfile: (name: string): Promise<Refusal> =>
      refusalOf(
        (async () => {
          const created = await broodApi.createProfile({ name, color: unusedColor(profiles) })
          setProfiles(await broodApi.profiles())
          setConfig(created)
        })(),
      ),

    updateProfile: (changes: Partial<Profile>): Promise<Refusal> =>
      profile === null
        ? Promise.resolve('No profile is open.')
        : refusalOf(
            (async () => {
              const updated = await broodApi.updateProfile(profile.name, changes)
              setProfiles(await broodApi.profiles())
              setConfig(updated)
            })(),
          ),

    deleteProfile: (name: string) =>
      run(
        broodApi.deleteProfile(name).then(async (left) => {
          setProfiles(await broodApi.profiles())
          setProjectChange({ kind: 'removed', names: projects.map((project) => project.name) })
          await applyConfig(left)
        }),
      ),

    deleteAllData: () =>
      run(
        broodApi.deleteAllData().then(async (emptied) => {
          setProfiles([])
          setProjectChange({ kind: 'removed', names: projects.map((project) => project.name) })
          await applyConfig(emptied)
        }),
      ),

    projects,
    recentProjects: config.recentProjects.slice(0, RECENT_LIMIT).map((name) => ({ name })),
    active: config.project === null ? null : { name: config.project },
    projectChange,
    docChange,
    renaming,
    roots,

    startRename: setRenaming,
    isTaken: (root: DocRoot, path: DocPath) => isNameTaken(entriesOf(root), path),

    create(kind: CreateKind, at: DocRef) {
      const entries = entriesOf(at.root)
      const path = untitledIn(entries, folderOf(entries, at.path), kind === 'note' ? '.md' : '')
      run(
        broodApi.createDoc(at.root, path, kind === 'folder' ? 'dir' : 'file').then(async () => {
          await loadTree()
          setRenaming({ root: at.root, path })
        }),
      )
    },

    async rename(ref: DocRef, name: string | null): Promise<Refusal> {
      if (name === null || name === basename(ref.path)) {
        setRenaming(null)
        return null
      }
      if (name.includes('/')) return 'A name cannot hold a slash.'
      const refusal = await refusalOf(moveOnServer(ref.root, ref.path, joinPath(parentOf(ref.path), name)))
      if (refusal === null) setRenaming(null)
      return refusal
    },

    move: (root: DocRoot, from: DocPath, to: DocPath) => run(moveOnServer(root, from, to)),

    remove(ref: DocRef) {
      const project = config.project
      run(
        broodApi.deleteDoc(ref.root, ref.path).then(async () => {
          reportDocChange(project, { kind: 'removed', root: ref.root, path: ref.path })
          await loadTree()
        }),
      )
    },

    createRepo: (repo: RepoCreate): Promise<Refusal> => refusalOf(broodApi.createRepo(repo).then(loadTree)),

    branches: (root: DocRoot) => broodApi.branches(root),
    // A branch is cut off the one the repo is open on, then opened.
    createBranch: (root: DocRoot, name: string): Promise<Refusal> =>
      refusalOf(
        broodApi
          .createBranch(root, name)
          .then(() => broodApi.openBranch(root, name))
          .then(loadTree),
      ),
    openBranch: (root: DocRoot, name: string) => run(broodApi.openBranch(root, name).then(loadTree)),
    removeBranch: (root: DocRoot, name: string) => run(broodApi.removeBranch(root, name).then(loadTree)),

    removeRepo(root: DocRoot) {
      const project = config.project
      run(
        broodApi.deleteRepo(repoOf(root)).then(async () => {
          reportDocChange(project, { kind: 'removed', root })
          await loadTree()
        }),
      )
    },

    switchTo: (name: string) => run(broodApi.openProject(name).then(applyConfig)),
    openFolder: () =>
      run(
        broodApi.chooseFolder().then(async (path) => {
          if (path !== null) await applyConfig(await broodApi.linkProject(path))
        }),
      ),
    chooseFolder: () => broodApi.chooseFolder(),
    createProject: (name: string, parent?: string): Promise<Refusal> => refusalOf(broodApi.createProject(name, parent).then(applyConfig)),
    renameProject: (from: string, to: string): Promise<Refusal> =>
      to === from
        ? Promise.resolve(null)
        : refusalOf(
            broodApi.renameProject(from, to).then((next) => {
              setProjectChange({ kind: 'renamed', from, to })
              return applyConfig(next)
            }),
          ),
    removeProject: (name: string) =>
      run(
        broodApi.deleteProject(name).then((next) => {
          setProjectChange({ kind: 'removed', names: [name] })
          return applyConfig(next)
        }),
      ),
  }
}
