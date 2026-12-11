import type { broodApi } from '@/api/BroodApi'
import type { DocRef, DocRoot } from '@/types/Doc'
import { isRoot } from '@/utils/doc/Roots'
import type { ExtensionPermission } from '@/types/Extension'

export interface ExtensionHost {
  project: string
  root?: DocRoot
  theme: 'light' | 'dark'
  extension: string
  view: string
  api: Pick<typeof broodApi, 'tree' | 'readDoc' | 'writeDoc' | 'events'>
  openDoc: (ref: DocRef) => void
}

export interface BridgedHost extends ExtensionHost {
  subscribe: (type: 'tree') => void
}

export interface ExtensionMethod {
  permission?: ExtensionPermission
  call: (host: BridgedHost, params: unknown[]) => Promise<unknown>
}

export interface ExtensionRequest {
  id: number
  method: string
  params: unknown[]
}

export type ExtensionAnswer = { id: number; result: unknown } | { id: number; error: string }

function rootOf(method: string, value: unknown): DocRoot {
  if (!isRoot(value)) throw new Error(`${method} takes a root, "project" or "repo:<name>", as its first parameter, not ${JSON.stringify(value)}.`)
  return value
}

function textOf(method: string, name: string, value: unknown): string {
  if (typeof value !== 'string') throw new Error(`${method} takes the ${name} as a string, not ${JSON.stringify(value)}.`)
  return value
}

export const EXTENSION_METHODS: Record<string, ExtensionMethod> = {
  context: {
    call: async ({ project, root, theme, extension, view }) => ({ project, root, theme, extension, view }),
  },
  'docs.list': {
    permission: 'docs:read',
    call: (host) => host.api.tree(),
  },
  'docs.read': {
    permission: 'docs:read',
    call: (host, [root, path]) => host.api.readDoc(host.project, rootOf('docs.read', root), textOf('docs.read', 'path', path)),
  },
  'docs.write': {
    permission: 'docs:write',
    call: async (host, [root, path, text]) => {
      await host.api.writeDoc(host.project, rootOf('docs.write', root), textOf('docs.write', 'path', path), textOf('docs.write', 'text', text))
    },
  },
  'tabs.openDoc': {
    permission: 'tabs',
    call: async (host, [root, path]) => host.openDoc({ root: rootOf('tabs.openDoc', root), path: textOf('tabs.openDoc', 'path', path) }),
  },
  'events.subscribe': {
    permission: 'events',
    call: async (host, [type]) => {
      if (type !== 'tree') throw new Error(`events.subscribe takes "tree", the one event brood sends, not ${JSON.stringify(type)}.`)
      host.subscribe(type)
    },
  },
}

export function requestOf(data: unknown): ExtensionRequest | null {
  if (typeof data !== 'object' || data === null) return null
  const { brood, id, method, params } = data as Record<string, unknown>
  if (brood !== 1 || typeof id !== 'number' || typeof method !== 'string' || !Array.isArray(params)) return null
  return { id, method, params }
}

export async function answerOf(
  methods: Record<string, ExtensionMethod>,
  granted: readonly ExtensionPermission[],
  host: BridgedHost,
  { id, method: name, params }: ExtensionRequest,
): Promise<ExtensionAnswer> {
  const method = Object.hasOwn(methods, name) ? methods[name] : undefined
  if (!method) return { id, error: `brood has no method ${name}.` }
  if (method.permission && !granted.includes(method.permission))
    return { id, error: `${name} needs the ${method.permission} permission, which this extension was not granted.` }
  try {
    return { id, result: await method.call(host, params) }
  } catch (error) {
    return { id, error: error instanceof Error ? error.message : String(error) }
  }
}
