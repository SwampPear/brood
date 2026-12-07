import type { Config } from '@/types/Config'
import type { DocPath, DocRoot, TreeRoot } from '@/types/Doc'
import type { Profile } from '@/types/Profile'
import type { Project } from '@/types/Project'
import type { Refusal } from '@/types/Refusal'
import type { TerminalClientMessage, TerminalServerMessage, TerminalSize } from '@/types/Terminal'
import { openReconnectingSocket } from './ReconnectingSocket'

const BASE_URL = process.env.NEXT_PUBLIC_API_URL ?? 'http://127.0.0.1:4242'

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

async function request<Answer>(method: string, path: string, body?: unknown): Promise<Answer> {
  const response = await fetch(`${BASE_URL}${path}`, {
    method,
    headers: body === undefined ? undefined : { 'content-type': 'application/json' },
    body: body === undefined ? undefined : JSON.stringify(body),
  })
  const answer = await response.json()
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
  updateProfile: (from: string, changes: Partial<Profile>) => request<Config>('PUT', '/api/profiles', { from, ...changes }),
  openProfile: (name: string) => request<Config>('POST', '/api/profiles/open', { name }),

  projects: () => request<{ projects: Project[] }>('GET', '/api/projects').then((answer) => answer.projects),
  createProject: (name: string) => request<Config>('POST', '/api/projects', { name }),
  openProject: (name: string) => request<Config>('POST', '/api/projects/open', { name }),
  renameProject: (from: string, to: string) => request<Config>('PUT', '/api/projects', { from, to }),
  deleteProject: (name: string) => request<Config>('DELETE', `/api/projects?${query({ name })}`),

  tree: () => request<{ roots: TreeRoot[] }>('GET', '/api/tree').then((answer) => answer.roots),
  createRepo: (name: string) => request<TreeRoot>('POST', '/api/repos', { name }),
  deleteRepo: (name: string) => request<{ ok: true }>('DELETE', `/api/repos?${query({ name })}`),

  createDoc: (root: DocRoot, path: DocPath, kind: 'file' | 'dir') => request<{ ok: true }>('POST', '/api/doc', { root, path, kind }),
  moveDoc: (root: DocRoot, from: DocPath, to: DocPath) => request<{ ok: true }>('POST', '/api/doc/move', { root, from, to }),
  deleteDoc: (root: DocRoot, path: DocPath) => request<{ ok: true }>('DELETE', `/api/doc?${query({ root, path })}`),

  deleteAllData: () => request<Config>('DELETE', '/api/data'),
  // The size is asked for on each reconnect, since the terminal may have been resized while the socket was away.
  terminal: (session: string, size: () => TerminalSize, onMessage: (message: TerminalServerMessage) => void, onLive: (live: boolean) => void) =>
    openReconnectingSocket<TerminalClientMessage, TerminalServerMessage>(
      () => {
        const { cols, rows } = size()
        return `${BASE_URL.replace(/^http/, 'ws')}/api/terminal?${query({ session, cols: String(cols), rows: String(rows) })}`
      },
      onMessage,
      onLive,
    ),
  closeTerminal: (session: string) => request<{ closed: boolean }>('DELETE', `/api/terminal?${query({ session })}`),
}
