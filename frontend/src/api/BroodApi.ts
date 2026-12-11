import type { Config } from '@/types/Config'
import type { BranchList, SleepResult } from '@/types/Branch'
import type { DocPath, DocRoot, TreeRoot } from '@/types/Doc'
import type { WorkspaceEvent } from '@/types/Event'
import type { TerminalAgentInfo } from '@/types/TerminalAgent'
import type { Automation, AutomationList, AutomationRun } from '@/types/Automation'
import type { Procedure, ProcedureList, ProcedureRun } from '@/types/Procedure'
import type { Dispute } from '@/types/A2A'
import type { Profile, ProfileChanges } from '@/types/Profile'
import type { Project } from '@/types/Project'
import type { Refusal } from '@/types/Refusal'
import type { RepoCreate, RepoDetails } from '@/types/Repo'
import type { TerminalClientMessage, TerminalOpening, TerminalServerMessage, TerminalSize, TerminalStateOf } from '@/types/Terminal'
import { openReconnectingSocket, type SocketHandlers } from './ReconnectingSocket'

const BASE_URL = process.env.NEXT_PUBLIC_API_URL ?? 'http://127.0.0.1:4242'

// An empty NEXT_PUBLIC_API_URL means the backend serves this site, so its sockets open on the page's own origin.
const socketBase = () => (BASE_URL || window.location.origin).replace(/^http/, 'ws')

const REFUSING_STATUSES = new Set([400, 404, 409])

// A request the server turned down for a reason it wrote for the person, as opposed to one that failed.
export class ApiRefusal extends Error {
  constructor(
    message: string,
    readonly status: number,
  ) {
    super(message)
  }
}

// The most a request sent as the page closes may carry; the browser refuses a larger keepalive body.
const KEEPALIVE_LIMIT = 64 * 1024

function parseAnswer(text: string) {
  try {
    return JSON.parse(text)
  } catch {
    return undefined
  }
}

// keepalive lets a request outlive the page, for a save sent as it closes. A body over the browser's limit goes without it, as the best that can be done.
async function request<Answer>(method: string, path: string, body?: unknown, keepalive = false): Promise<Answer> {
  const payload = body === undefined ? undefined : JSON.stringify(body)
  const response = await fetch(`${BASE_URL}${path}`, {
    method,
    keepalive: keepalive && payload !== undefined && new Blob([payload]).size < KEEPALIVE_LIMIT,
    headers: payload === undefined ? undefined : { 'content-type': 'application/json' },
    body: payload,
  })
  const answer = parseAnswer(await response.text())
  // A route the server does not know is answered in plain words by the server's router, as one from a backend older than the page is.
  if (answer === undefined)
    throw new Error(
      `${method} ${path} answered ${response.status} with nothing brood wrote: the backend may be older than this page and need restarting.`,
    )
  if (REFUSING_STATUSES.has(response.status)) throw new ApiRefusal(answer.error, response.status)
  if (!response.ok) throw new Error(answer.error ?? `${method} ${path} answered ${response.status}`)
  return answer
}

// Null once the work is done, or the server's reason when it refused; any other failure still throws.
export async function refusalOf(work: Promise<unknown>): Promise<Refusal> {
  try {
    await work
    return null
  } catch (error) {
    if (error instanceof ApiRefusal) return error.message
    throw error
  }
}

const query = (params: Record<string, string>) => new URLSearchParams(params).toString()

export const broodApi = {
  config: () => request<Config>('GET', '/api/config'),

  profiles: () => request<{ profiles: Profile[] }>('GET', '/api/profiles').then((answer) => answer.profiles),
  createProfile: (profile: Pick<Profile, 'name' | 'color'>) => request<Config>('POST', '/api/profiles', profile),
  updateProfile: (from: string, changes: ProfileChanges) => request<Config>('PUT', '/api/profiles', { from, ...changes }),
  unlockMother: (passphrase: string) => request<{ ok: true }>('POST', '/api/mother/unlock', { passphrase }),
  disputes: () => request<{ disputes: Dispute[] }>('GET', '/api/a2a/disputes').then((answer) => answer.disputes),
  openProfile: (name: string) => request<Config>('POST', '/api/profiles/open', { name }),
  deleteProfile: (name: string) => request<Config>('DELETE', `/api/profiles?${query({ name })}`),

  projects: () => request<{ projects: Project[] }>('GET', '/api/projects').then((answer) => answer.projects),
  createProject: (name: string, parent: string) => request<Config>('POST', '/api/projects', { name, parent }),
  openProject: (name: string) => request<Config>('POST', '/api/projects/open', { name }),
  linkProject: (path: string) => request<Config>('POST', '/api/projects/link', { path }),
  // Answers null when the person closes the dialog without choosing.
  chooseFolder: () => request<{ path: string | null }>('POST', '/api/folders/choose').then((answer) => answer.path),
  renameProject: (from: string, to: string) => request<Config>('PUT', '/api/projects', { from, to }),
  deleteProject: (name: string) => request<Config>('DELETE', `/api/projects?${query({ name })}`),

  tree: () => request<{ roots: TreeRoot[] }>('GET', '/api/tree').then((answer) => answer.roots),
  createRepo: (repo: RepoCreate) => request<TreeRoot>('POST', '/api/repos', repo),
  renameRepo: (from: string, to: string) => request<{ ok: true }>('PUT', '/api/repos', { from, to }),
  setDefaultBranch: (name: string, branch: string) => request<RepoDetails>('PUT', '/api/repos/default-branch', { name, branch }),
  repoDetails: (name: string) => request<RepoDetails>('GET', `/api/repos/details?${query({ name })}`),
  deleteRepo: (name: string) => request<{ ok: true }>('DELETE', `/api/repos?${query({ name })}`),

  readDoc: (project: string, root: DocRoot, path: DocPath) =>
    request<{ text: string }>('GET', `/api/doc?${query({ project, root, path })}`).then((answer) => answer.text),
  // An address rather than a request, for an <img> to load.
  imageUrl: (project: string, root: DocRoot, path: DocPath) => `${BASE_URL}/api/doc/image?${query({ project, root, path })}`,
  writeDoc: (project: string, root: DocRoot, path: DocPath, text: string, keepalive = false) =>
    request<{ ok: true }>('PUT', '/api/doc', { project, root, path, text }, keepalive),

  branches: (root: DocRoot) => request<BranchList>('GET', `/api/branches?${query({ root })}`),
  createBranch: (root: DocRoot, name: string) => request<BranchList>('POST', '/api/branches', { root, name }),
  openBranch: (root: DocRoot, name: string) => request<BranchList>('POST', '/api/branches/open', { root, name }),
  deleteWorktree: (root: DocRoot, name: string) => request<BranchList>('DELETE', `/api/branches?${query({ root, name })}`),
  sleepWorktree: (root: DocRoot, name: string) => request<SleepResult>('POST', '/api/branches/sleep', { root, name }),
  sleepDormant: (root: DocRoot) => request<SleepResult>('POST', '/api/branches/sleep-dormant', { root }),
  discardSetAside: (root: DocRoot, name: string) => request<BranchList>('DELETE', `/api/branches/asleep?${query({ root, name })}`),

  createDoc: (root: DocRoot, path: DocPath, kind: 'file' | 'dir') => request<{ ok: true }>('POST', '/api/doc', { root, path, kind }),
  moveDoc: (root: DocRoot, from: DocPath, to: DocPath) => request<{ ok: true }>('POST', '/api/doc/move', { root, from, to }),
  deleteDoc: (root: DocRoot, path: DocPath) => request<{ ok: true }>('DELETE', `/api/doc?${query({ root, path })}`),

  terminalAgents: () => request<{ agents: TerminalAgentInfo[] }>('GET', '/api/agents').then((answer) => answer.agents),

  automations: () => request<AutomationList>('GET', '/api/automations'),
  createAutomation: (automation: Automation) => request<Automation>('POST', '/api/automations', automation),
  saveAutomation: (automation: Automation) => request<Automation>('PUT', '/api/automations', automation),
  deleteAutomation: (name: string) => request<{ ok: true }>('DELETE', `/api/automations?${query({ name })}`),
  renameAutomation: (from: string, to: string) => request<{ ok: true }>('POST', '/api/automations/rename', { from, to }),
  runAutomation: (name: string) => request<AutomationRun>('POST', '/api/automations/run', { name }),
  procedures: () => request<ProcedureList>('GET', '/api/procedures'),
  createProcedure: (procedure: Procedure) => request<Procedure>('POST', '/api/procedures', procedure),
  saveProcedure: (procedure: Procedure) => request<Procedure>('PUT', '/api/procedures', procedure),
  deleteProcedure: (name: string) => request<{ ok: true }>('DELETE', `/api/procedures?${query({ name })}`),
  renameProcedure: (from: string, to: string) => request<{ ok: true }>('POST', '/api/procedures/rename', { from, to }),
  runProcedure: (name: string) => request<ProcedureRun>('POST', '/api/procedures/run', { name }),
  stopProcedure: (name: string) => request<{ ok: true }>('POST', '/api/procedures/stop', { name }),
  answerProcedureStep: (procedure: string, node: string, question: string, answer: string) =>
    request<{ ok: true }>('POST', '/api/procedures/answer', { procedure, node, question, answer }),

  // The opening and size are asked for on each reconnect, since either may have changed while the socket was away.
  terminal: (session: string, opening: () => TerminalOpening, size: () => TerminalSize, handlers: SocketHandlers<TerminalServerMessage>) =>
    openReconnectingSocket<TerminalClientMessage, TerminalServerMessage>(() => {
      const { project, root, terminalAgent, mother, scheme } = opening()
      const { cols, rows } = size()
      const params = {
        session,
        project,
        scheme,
        cols: String(cols),
        rows: String(rows),
        ...(root && { root }),
        ...(terminalAgent && { agent: terminalAgent }),
        ...(mother && { mother: '1' }),
      }
      return `${socketBase()}/api/terminal?${query(params)}`
    }, handlers),
  // A shell already running, shown without being typed into; one that is gone is closed for good and none is made in its place.
  watchTerminal: (session: string, size: () => TerminalSize, handlers: SocketHandlers<TerminalServerMessage>) =>
    openReconnectingSocket<TerminalClientMessage, TerminalServerMessage>(() => {
      const { cols, rows } = size()
      return `${socketBase()}/api/terminal?${query({ session, watch: '1', cols: String(cols), rows: String(rows) })}`
    }, handlers),
  events: (handlers: SocketHandlers<WorkspaceEvent>) => openReconnectingSocket<never, WorkspaceEvent>(() => `${socketBase()}/api/events`, handlers),
  terminalStates: () => request<{ terminals: TerminalStateOf[] }>('GET', '/api/terminals').then((answer) => answer.terminals),
  closeTerminal: (session: string) => request<{ closed: boolean }>('DELETE', `/api/terminal?${query({ session })}`),
}
