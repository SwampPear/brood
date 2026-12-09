'use client'

import { useEffect, useRef, useState } from 'react'
import { broodApi, refusalOf } from '@/api/BroodApi'
import type { AgentInfo } from '@/types/Agent'
import type { Config } from '@/types/Config'
import {
  repoOf,
  repoRoot,
  worktreeBranchOf,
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
import type { Project, ScopeChange } from '@/types/Project'
import type { Refusal } from '@/types/Refusal'
import type { RepoCreate } from '@/types/Repo'
import type { WorkspaceEvent } from '@/types/Event'
import type { TerminalState } from '@/types/Terminal'
import { messageOf } from '@/utils/Errors'
import { OPAL_HUES } from '@/utils/Opal'
import { basename, joinPath, parentOf } from '@/utils/Path'
import { scopeOf } from '@/utils/Scopes'
import { withTerminalChange } from '@/utils/TerminalStates'
import { folderOf, isNameTaken, untitledIn } from '@/utils/Tree'

type TerminalEvent = Extract<WorkspaceEvent, { type: 'terminal' }>

// Changes heard from disk inside this window are read once.
const TREE_RELOAD_MS = 60

const EMPTY_CONFIG: Config = { profile: null, project: null }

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
  const [terminalStates, setTerminalStates] = useState<Record<string, TerminalState>>({})
  const [renaming, setRenaming] = useState<DocRef | null>(null)
  // What went wrong that nobody asked to be told about in a field: the server down, or an answer that was not a refusal.
  const [failure, setFailure] = useState<string | null>(null)
  const [loaded, setLoaded] = useState(false)
  // The last project renamed or deleted, for state filed under project names to follow.
  const [scopeChange, setScopeChange] = useState<ScopeChange | null>(null)
  // The last document moved or deleted, for open tabs to follow.
  const [docChange, setDocChange] = useState<DocChange | null>(null)

  const entriesOf = (root: DocRoot): TreeEntry[] => roots.find((tree) => tree.root === root)?.entries ?? []

  function reportFailure(error: unknown) {
    setFailure(messageOf(error))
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
    await Promise.all([broodApi.projects().then(setProjects), loadTree()])
  }

  // A profile has projects of its own, so a change of profile is a change of project list too.
  async function applyProfiles(next: Config) {
    setProfiles(await broodApi.profiles())
    await applyConfig(next)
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
    const reloadEverything = () =>
      Promise.all([broodApi.config().then(setConfig), broodApi.projects().then(setProjects), loadTree()]).catch(reportFailure)
    // Every state is read again on each connection, since a shell may have changed while the socket was away. Changes heard while the list is on its way are newer than it, so they are laid over it.
    let heardDuringReload: TerminalEvent[] | null = null
    const reloadTerminalStates = () => {
      const heard: TerminalEvent[] = []
      heardDuringReload = heard
      broodApi
        .terminalStates()
        .then((terminals) => {
          if (heardDuringReload === heard) heardDuringReload = null
          const listed = Object.fromEntries(terminals.map(({ session, state }) => [session, state]))
          setTerminalStates(heard.reduce((states, { session, state }) => withTerminalChange(states, session, state), listed))
        })
        .catch(reportFailure)
    }
    const connection = broodApi.events({
      onMessage: (event) => {
        if (event.type === 'tree') return reloadTree()
        heardDuringReload?.push(event)
        setTerminalStates((current) => withTerminalChange(current, event.session, event.state))
      },
      onLive: (live) => {
        if (live) reloadTerminalStates()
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

  const scope = config.profile !== null && config.project !== null ? scopeOf(config.profile, config.project) : null

  function changeProjectScope(change: (profile: string) => ScopeChange) {
    if (config.profile !== null) setScopeChange(change(config.profile))
  }

  // The scope is read as the request goes out, since another project may open while it is out.
  function changeTree(work: Promise<unknown>, change: DocTreeChange) {
    const changed = scope
    return work.then(async () => {
      if (changed !== null) setDocChange({ ...change, scope: changed })
      await loadTree()
    })
  }

  const moveOnServer = (root: DocRoot, from: DocPath, to: DocPath) => changeTree(broodApi.moveDoc(root, from, to), { kind: 'moved', root, from, to })

  const profile = profiles.find((known) => known.name === config.profile) ?? null

  return {
    loaded,
    failure,
    agents,
    terminalStates,
    profiles,
    profile,
    switchProfile: (name: string) => run(broodApi.openProfile(name).then(applyConfig)),

    createProfile: (name: string): Promise<Refusal> => refusalOf(broodApi.createProfile({ name, color: unusedColor(profiles) }).then(applyProfiles)),

    updateProfile: (changes: Partial<Profile>): Promise<Refusal> =>
      profile === null
        ? Promise.resolve('No profile is open.')
        : refusalOf(
            broodApi.updateProfile(profile.name, changes).then((next) => {
              if (changes.name !== undefined && changes.name !== profile.name)
                setScopeChange({ kind: 'renamed', from: profile.name, to: changes.name })
              return applyProfiles(next)
            }),
          ),

    deleteProfile: (name: string) =>
      run(
        broodApi.deleteProfile(name).then((next) => {
          setScopeChange({ kind: 'removed', scopes: [name] })
          return applyProfiles(next)
        }),
      ),

    projects,
    active: config.project === null ? null : { name: config.project },
    scope,
    scopeChange,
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

    remove: (ref: DocRef) => run(changeTree(broodApi.deleteDoc(ref.root, ref.path), { kind: 'removed', root: ref.root, path: ref.path })),

    createRepo: (repo: RepoCreate): Promise<Refusal> => refusalOf(broodApi.createRepo(repo).then(loadTree)),

    branches: (root: DocRoot) => broodApi.branches(root),
    createBranch: (root: DocRoot, name: string): Promise<Refusal> => refusalOf(broodApi.createBranch(root, name).then(loadTree)),
    openBranch: (root: DocRoot, name: string) => run(broodApi.openBranch(root, name).then(loadTree)),
    deleteWorktree: (root: DocRoot) =>
      run(changeTree(broodApi.deleteWorktree(repoRoot(repoOf(root)), worktreeBranchOf(root) ?? ''), { kind: 'removed', root })),

    removeRepo: (name: string) => run(changeTree(broodApi.deleteRepo(name), { kind: 'removed', root: repoRoot(name) })),
    renameRepo: (from: string, to: string): Promise<Refusal> =>
      to === from ? Promise.resolve(null) : refusalOf(changeTree(broodApi.renameRepo(from, to), { kind: 'repo-renamed', from, to })),
    repoDetails: (name: string) => broodApi.repoDetails(name),
    setDefaultBranch: (name: string, branch: string): Promise<Refusal> => refusalOf(broodApi.setDefaultBranch(name, branch).then(loadTree)),

    switchTo: (name: string) => run(broodApi.openProject(name).then(applyConfig)),
    createProject: (name: string): Promise<Refusal> => refusalOf(broodApi.createProject(name).then(applyConfig)),
    renameProject: (from: string, to: string): Promise<Refusal> =>
      to === from
        ? Promise.resolve(null)
        : refusalOf(
            broodApi.renameProject(from, to).then((next) => {
              changeProjectScope((profile) => ({ kind: 'renamed', from: scopeOf(profile, from), to: scopeOf(profile, to) }))
              return applyConfig(next)
            }),
          ),
    removeProject: (name: string) =>
      run(
        broodApi.deleteProject(name).then((next) => {
          changeProjectScope((profile) => ({ kind: 'removed', scopes: [scopeOf(profile, name)] }))
          return applyConfig(next)
        }),
      ),
  }
}
