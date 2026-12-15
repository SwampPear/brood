import type { Config } from '@/types/Config'
import type { BranchList, SleepResult } from '@/types/Branch'
import type { DocPath, DocRoot } from '@/types/Doc'
import type { TreeRoot } from '@/types/Tree'
import type { WorkspaceEvent } from '@/types/Event'
import type { Agent, AgentList, AgentRun } from '@/types/Agent'
import type { Automation, AutomationList, AutomationRun } from '@/types/Automation'
import type { DecisionAnswer, DecisionRequest } from '@/types/Decide'
import type { GenerateRequest, ModelsSettings, ModelsSettingsChange } from '@/types/Models'
import type { Connector } from '@/types/Connector'
import type { Extension, ExtensionSettings, ExtensionSource } from '@/types/Extension'
import type { Profile, ProfileChanges } from '@/types/Profile'
import type { Project } from '@/types/Project'
import type { Refusal } from '@/types/Refusal'
import type { RepoCreate, RepoDetails } from '@/types/Repo'
import type {
  TerminalAgentInfo,
  TerminalClientMessage,
  TerminalOpening,
  TerminalServerMessage,
  TerminalSize,
  TerminalStateOf,
} from '@/types/Terminal'
import { openReconnectingSocket, type SocketHandlers } from './ReconnectingSocket'

const BASE_URL = process.env.NEXT_PUBLIC_API_URL ?? 'http://127.0.0.1:4242'

// An empty NEXT_PUBLIC_API_URL means the backend serves this site, so its sockets open on the page's own origin.
const socketBase = () => (BASE_URL || window.location.origin).replace(/^http/, 'ws')

const REFUSING_STATUSES = new Set([400, 404, 409])

export class ApiRefusal extends Error {
  constructor(
    message: string,
    readonly status: number,
  ) {
    super(message)
  }
}

// The browser refuses a keepalive body larger than this, so a bigger save sent as the page closes goes without keepalive.
const KEEPALIVE_LIMIT = 64 * 1024

function parseAnswer(text: string) {
  try {
    return JSON.parse(text)
  } catch {
    return undefined
  }
}

async function request<Answer>(method: string, path: string, body?: unknown, asPageCloses = false): Promise<Answer> {
  const payload = body === undefined ? undefined : JSON.stringify(body)
  const response = await fetch(`${BASE_URL}${path}`, {
    method,
    keepalive: asPageCloses && payload !== undefined && new Blob([payload]).size < KEEPALIVE_LIMIT,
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

const socketUrl = (path: string, params: Record<string, string>) => `${socketBase()}${path}?${query(params)}`

const sizeParams = ({ cols, rows }: TerminalSize) => ({ cols: String(cols), rows: String(rows) })

export const broodApi = {
  config: () => request<Config>('GET', '/api/config'),

  profiles: () => request<{ profiles: Profile[] }>('GET', '/api/profiles').then((answer) => answer.profiles),
  createProfile: (profile: Pick<Profile, 'name' | 'color'>) => request<Config>('POST', '/api/profiles', profile),
  updateProfile: (from: string, changes: ProfileChanges) => request<Config>('PUT', '/api/profiles', { from, ...changes }),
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
  imageUrl: (project: string, root: DocRoot, path: DocPath) => `${BASE_URL}/api/doc/image?${query({ project, root, path })}`,
  imageDataUrl: async (project: string, root: DocRoot, path: DocPath) => {
    const response = await fetch(broodApi.imageUrl(project, root, path))
    if (!response.ok) throw new Error(`${path} could not be loaded as an image.`)
    const image = await response.blob()
    return new Promise<string>((resolve, reject) => {
      const reader = new FileReader()
      reader.onload = () => resolve(reader.result as string)
      reader.onerror = () => reject(reader.error)
      reader.readAsDataURL(image)
    })
  },
  extensionFileUrl: (extension: { baseUrl: string }, entry: string) => `${BASE_URL || window.location.origin}${extension.baseUrl}${entry}`,
  writeDoc: (project: string, root: DocRoot, path: DocPath, text: string, asPageCloses = false) =>
    request<{ ok: true }>('PUT', '/api/doc', { project, root, path, text }, asPageCloses),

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

  terminalAgents: () => request<{ terminalAgents: TerminalAgentInfo[] }>('GET', '/api/terminal-agents').then((answer) => answer.terminalAgents),
  extensions: () => request<{ extensions: Extension[] }>('GET', '/api/extensions').then((answer) => answer.extensions),
  extensionSettings: (source: ExtensionSource, name: string) =>
    request<{ settings: ExtensionSettings }>('GET', `/api/extensions/settings?${query({ source, name })}`).then((answer) => answer.settings),
  writeExtensionSettings: (source: ExtensionSource, name: string, settings: ExtensionSettings) =>
    request<{ ok: true }>('PUT', '/api/extensions/settings', { source, name, settings }),
  decide: (decision: DecisionRequest) => request<{ answers: Record<string, DecisionAnswer> }>('POST', '/api/decide', decision),
  generate: (generation: GenerateRequest) => request<{ value: unknown }>('POST', '/api/generate', generation),
  modelsSettings: () => request<ModelsSettings>('GET', '/api/models/settings'),
  writeModelsSettings: (change: ModelsSettingsChange) => request<ModelsSettings>('PUT', '/api/models/settings', change),

  agents: () => request<AgentList>('GET', '/api/agents'),
  createAgent: (agent: Agent) => request<Agent>('POST', '/api/agents', agent),
  saveAgent: (agent: Agent) => request<Agent>('PUT', '/api/agents', agent),
  deleteAgent: (name: string) => request<{ ok: true }>('DELETE', `/api/agents?${query({ name })}`),
  renameAgent: (from: string, to: string) => request<{ ok: true }>('POST', '/api/agents/rename', { from, to }),
  runAgent: (name: string) => request<AgentRun>('POST', '/api/agents/run', { name }),
  automations: () => request<AutomationList>('GET', '/api/automations'),
  createAutomation: (automation: Automation) => request<Automation>('POST', '/api/automations', automation),
  saveAutomation: (automation: Automation) => request<Automation>('PUT', '/api/automations', automation),
  deleteAutomation: (name: string) => request<{ ok: true }>('DELETE', `/api/automations?${query({ name })}`),
  renameAutomation: (from: string, to: string) => request<{ ok: true }>('POST', '/api/automations/rename', { from, to }),
  runAutomation: (name: string) => request<AutomationRun>('POST', '/api/automations/run', { name }),
  stopAutomation: (name: string) => request<{ ok: true }>('POST', '/api/automations/stop', { name }),
  answerAutomationStep: (automation: string, node: string, question: string, answer: string) =>
    request<{ ok: true }>('POST', '/api/automations/answer', { automation, node, question, answer }),

  connectors: () => request<Connector[]>('GET', '/api/connectors'),
  connect: (id: string, token: string) => request<Connector>('PUT', `/api/connectors/${id}`, { token }),
  disconnect: (id: string) => request<{ ok: true }>('DELETE', `/api/connectors/${id}`),

  // The opening and size are asked for on each reconnect, since either may have changed while the socket was away.
  terminal: (session: string, opening: () => TerminalOpening, size: () => TerminalSize, handlers: SocketHandlers<TerminalServerMessage>) =>
    openReconnectingSocket<TerminalClientMessage, TerminalServerMessage>(() => {
      const { project, root, terminalAgent, scheme } = opening()
      return socketUrl('/api/terminal', {
        session,
        project,
        scheme,
        ...sizeParams(size()),
        ...(root && { root }),
        ...(terminalAgent && { terminalAgent }),
      })
    }, handlers),
  // A shell already running, shown without being typed into; one that is gone is closed for good and none is made in its place.
  watchTerminal: (session: string, size: () => TerminalSize, handlers: SocketHandlers<TerminalServerMessage>) =>
    openReconnectingSocket<TerminalClientMessage, TerminalServerMessage>(
      () => socketUrl('/api/terminal', { session, watch: '1', ...sizeParams(size()) }),
      handlers,
    ),
  events: (handlers: SocketHandlers<WorkspaceEvent>) => openReconnectingSocket<never, WorkspaceEvent>(() => `${socketBase()}/api/events`, handlers),
  terminalStates: () => request<{ terminals: TerminalStateOf[] }>('GET', '/api/terminals').then((answer) => answer.terminals),
  closeTerminal: (session: string) => request<{ closed: boolean }>('DELETE', `/api/terminal?${query({ session })}`),
}
