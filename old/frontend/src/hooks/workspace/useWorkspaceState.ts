'use client'

import { useEffect, useRef, useState } from 'react'
import { broodApi, refusalOf } from '@/api/BroodApi'
import type { TerminalAgentInfo } from '@/types/Terminal'
import type { SleepResult } from '@/types/Branch'
import type { Config } from '@/types/Config'
import { PROJECT_ROOT, type DocChange, type DocPath, type DocTreeChange, type DocRef, type DocRoot } from '@/types/Doc'
import type { CreateKind, TreeEntry, TreeRoot } from '@/types/Tree'
import { repoOf, repoRoot, worktreeBranchOf, worktreeRoot } from '@/utils/doc/Roots'
import type { Profile, ProfileChanges } from '@/types/Profile'
import type { Project, ScopeChange } from '@/types/Project'
import type { Refusal } from '@/types/Refusal'
import type { RepoCreate } from '@/types/Repo'
import type { WorkspaceEvent } from '@/types/Event'
import type { TerminalState } from '@/types/Terminal'
import { messageOf } from '@/utils/core/Errors'
import { basename, joinPath, parentOf } from '@/utils/core/Path'
import { OPAL_HUES, SAND, themeOf } from '@/utils/core/Themes'
import { sleptNotice } from '@/utils/explorer/BranchSleep'
import { extensionKeyOf } from '@/utils/extensions/ExtensionLook'
import { withTerminalChange } from '@/utils/terminal/TerminalStates'
import { folderOf, isNameTaken, untitledIn } from '@/utils/explorer/Tree'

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
  // The project the roots were read for, since they lag a project just opened until its tree arrives.
  const [rootsScope, setRootsScope] = useState<string | null>(null)
  const [terminalAgents, setTerminalAgents] = useState<TerminalAgentInfo[]>([])
  // Counts what the events socket has heard that may change the project's agents: a run starting or ending, or a file under the project's notes.
  const [agentsHeard, setAgentsHeard] = useState(0)
  // Counts what may change the project's automations: an automation run changing, or a file under the project's notes.
  const [automationsHeard, setAutomationsHeard] = useState(0)
  // Counts what may change the project's extensions: a file under the project's notes.
  const [extensionsHeard, setExtensionsHeard] = useState(0)
  // Counts the changes heard in each extension's folder, by extensionKeyOf, for its open pages to load again.
  const [extensionReloads, setExtensionReloads] = useState<Record<string, number>>({})
  const [terminalStates, setTerminalStates] = useState<Record<string, TerminalState>>({})
  const [renaming, setRenaming] = useState<DocRef | null>(null)
  // What went wrong that nobody asked to be told about in a field: the server down, or an answer that was not a refusal.
  const [failure, setFailure] = useState<string | null>(null)
  // What the app did on its own that the person should hear about, such as worktrees put to sleep.
  const [notice, setNotice] = useState<string | null>(null)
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
  // The project open now, for what the events socket hears, since its handler outlives every render.
  const scopeNow = useRef<string | null>(null)

  const loadTree = () => loadTreeOf(scopeNow.current)

  const loadTreeOf = async (forScope: string | null) => {
    const read = ++treeReads.current
    const next = await broodApi.tree()
    if (read !== treeReads.current) return
    setRoots(next)
    setRootsScope(forScope)
  }

  async function applyConfig(next: Config) {
    if (next.project !== config.project) setRenaming(null)
    setConfig(next)
    await Promise.all([broodApi.projects().then(setProjects), loadTreeOf(next.project)])
  }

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
    Promise.all([broodApi.config(), broodApi.profiles(), broodApi.projects(), tree, broodApi.terminalAgents()])
      .then(([loadedConfig, loadedProfiles, loadedProjects, loadedRoots, loadedTerminalAgents]) => {
        setConfig(loadedConfig)
        setProfiles(loadedProfiles)
        setProjects(loadedProjects)
        setRoots(loadedRoots)
        setRootsScope(loadedConfig.project)
        setTerminalAgents(loadedTerminalAgents)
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
      Promise.all([
        broodApi.config().then((next) => {
          setConfig(next)
          return loadTreeOf(next.project)
        }),
        broodApi.projects().then(setProjects),
      ]).catch(reportFailure)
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
        if (event.type === 'terminal') {
          heardDuringReload?.push(event)
          return setTerminalStates((current) => withTerminalChange(current, event.session, event.state))
        }
        if (event.type === 'agents') return setAgentsHeard((count) => count + 1)
        if (event.type === 'automations') return setAutomationsHeard((count) => count + 1)
        if (event.type === 'extension') {
          const key = extensionKeyOf(event)
          setExtensionsHeard((count) => count + 1)
          return setExtensionReloads((current) => ({ ...current, [key]: (current[key] ?? 0) + 1 }))
        }
        if (event.type === 'tree' && event.root === PROJECT_ROOT) {
          setAgentsHeard((count) => count + 1)
          setAutomationsHeard((count) => count + 1)
          setExtensionsHeard((count) => count + 1)
        }
        if (event.type === 'slept') {
          const repo = repoOf(event.root)
          setNotice(sleptNotice(repo, event.branches, event.freedBytes))
          if (scopeNow.current !== null)
            setDocChange({ kind: 'roots-removed', roots: event.branches.map((branch) => worktreeRoot(repo, branch)), scope: scopeNow.current })
        }
        reloadTree()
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

  const scope = config.project
  scopeNow.current = scope

  // The scope is read as the request goes out, since another project may open while it is out.
  function changeTree(work: Promise<unknown>, change: DocTreeChange) {
    const changed = scope
    return work.then(async () => {
      if (changed !== null) setDocChange({ ...change, scope: changed })
      await loadTree()
    })
  }

  // A worktree put to sleep leaves the tree, so its open documents close as a removed one's do. What slept is told as a notice, and what could not sleep as a failure, in the server's words.
  async function sleptOnServer(root: DocRoot, work: Promise<SleepResult>): Promise<void> {
    const repo = repoOf(root)
    await run(
      work.then(async (result) => {
        await changeTree(Promise.resolve(), { kind: 'roots-removed', roots: result.slept.map((branch) => worktreeRoot(repo, branch)) })
        setNotice(result.slept.length > 0 ? sleptNotice(repo, result.slept, result.freedBytes) : null)
        if (result.blocked.length > 0) throw new Error(result.blocked.map((one) => `${one.name} cannot sleep: it ${one.reason}.`).join(' '))
      }),
    )
  }

  const moveOnServer = (root: DocRoot, from: DocPath, to: DocPath) => changeTree(broodApi.moveDoc(root, from, to), { kind: 'moved', root, from, to })

  const profile = profiles.find((known) => known.name === config.profile) ?? null

  return {
    loaded,
    failure,
    terminalAgents,
    agentsHeard,
    automationsHeard,
    extensionsHeard,
    extensionReloads,
    terminalStates,
    profiles,
    profile,
    theme: themeOf(profile?.theme ?? SAND.id),
    switchProfile: (name: string) => run(broodApi.openProfile(name).then(applyConfig)),

    createProfile: (name: string): Promise<Refusal> => refusalOf(broodApi.createProfile({ name, color: unusedColor(profiles) }).then(applyProfiles)),

    updateProfile: (changes: ProfileChanges): Promise<Refusal> =>
      profile === null ? Promise.resolve('No profile is open.') : refusalOf(broodApi.updateProfile(profile.name, changes).then(applyProfiles)),

    deleteProfile: (name: string) => run(broodApi.deleteProfile(name).then(applyProfiles)),

    projects,
    active: config.project === null ? null : { name: config.project },
    scope,
    scopeChange,
    docChange,
    renaming,
    roots,
    rootsScope,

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

    sleepWorktree: (root: DocRoot, name: string) => sleptOnServer(root, broodApi.sleepWorktree(repoRoot(repoOf(root)), name)),
    sleepDormant: (root: DocRoot) => sleptOnServer(root, broodApi.sleepDormant(repoRoot(repoOf(root)))),
    discardSetAside: (root: DocRoot, name: string) => run(broodApi.discardSetAside(repoRoot(repoOf(root)), name)),
    notice,
    dismissNotice: () => setNotice(null),

    removeRepo: (name: string) => run(changeTree(broodApi.deleteRepo(name), { kind: 'removed', root: repoRoot(name) })),
    renameRepo: (from: string, to: string): Promise<Refusal> =>
      to === from ? Promise.resolve(null) : refusalOf(changeTree(broodApi.renameRepo(from, to), { kind: 'repo-renamed', from, to })),
    repoDetails: (name: string) => broodApi.repoDetails(name),
    setDefaultBranch: (name: string, branch: string): Promise<Refusal> => refusalOf(broodApi.setDefaultBranch(name, branch).then(loadTree)),

    switchTo: (name: string) => run(broodApi.openProject(name).then(applyConfig)),
    openFolder: () =>
      run(
        broodApi.chooseFolder().then(async (path) => {
          if (path !== null) await applyConfig(await broodApi.linkProject(path))
        }),
      ),
    chooseFolder: () => broodApi.chooseFolder(),
    createProject: (name: string, parent: string): Promise<Refusal> => refusalOf(broodApi.createProject(name, parent).then(applyConfig)),
    renameProject: (from: string, to: string): Promise<Refusal> =>
      to === from
        ? Promise.resolve(null)
        : refusalOf(
            broodApi.renameProject(from, to).then((next) => {
              setScopeChange({ kind: 'renamed', from, to })
              return applyConfig(next)
            }),
          ),
    removeProject: (name: string) =>
      run(
        broodApi.deleteProject(name).then((next) => {
          setScopeChange({ kind: 'removed', scopes: [name] })
          return applyConfig(next)
        }),
      ),
  }
}
