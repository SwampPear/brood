import type { broodApi } from '@/api/BroodApi'
import { PROJECT_ROOT, type DocRef, type DocRoot } from '@/types/Doc'
import { isRoot } from '@/utils/doc/Roots'
import type { DecisionRequest } from '@/types/Decide'
import type { GenerateRequest } from '@/types/Models'
import type { ExtensionPermission, ExtensionSource } from '@/types/Extension'
import { AGENTS_FOLDER } from '@/types/Agent'
import { AUTOMATIONS_FOLDER } from '@/types/Automation'
import { resolveFrom } from '@/utils/core/Path'

// The file a file handler's page was opened on. Its text is the tab's own, saved and followed on disk by brood.
export interface HostedFile {
  path: string
  read: () => string
  write: (text: string) => void
}

export interface ExtensionHost {
  project: string
  root?: DocRoot
  theme: 'light' | 'dark'
  colors: Record<string, string>
  file?: HostedFile
  source: ExtensionSource
  extension: string
  view: string
  api: Pick<typeof broodApi, 'tree' | 'readDoc' | 'writeDoc' | 'events' | 'imageDataUrl' | 'extensionSettings' | 'decide' | 'generate'>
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

const BROODS_OWN_FOLDERS = [AGENTS_FOLDER, AUTOMATIONS_FOLDER, 'extensions']

// A hidden file can be git's config or a secret, and a file in one of brood's own folders is run: an agent's instructions, or another extension's page with that extension's grants. The disk may not tell upper case from lower, so neither does this.
function pathOf(method: string, root: DocRoot, value: unknown, changing: boolean): string {
  const path = textOf(method, 'path', value)
  const segments = path.split('/')
  if (segments.some((segment) => segment.startsWith('.')))
    throw new Error(`${method} cannot reach ${path}: an extension reaches no file or folder whose name starts with a dot.`)
  if (changing && root === PROJECT_ROOT && BROODS_OWN_FOLDERS.includes(segments[0].toLowerCase()))
    throw new Error(`${method} cannot change ${path}: an extension changes nothing in the project's ${segments[0].toLowerCase()} folder.`)
  return path
}

function fileOf(method: string, host: BridgedHost): HostedFile & { root: DocRoot } {
  if (!host.file || !host.root) throw new Error(`${method} is for a page brood opened on a file, and this one was opened as a tab of its own.`)
  return { ...host.file, root: host.root }
}

export const EXTENSION_METHODS: Record<string, ExtensionMethod> = {
  context: {
    call: async ({ project, root, theme, colors, extension, view }) => ({ project, root, theme, colors, extension, view }),
  },
  'docs.list': {
    permission: 'docs:read',
    call: (host) => host.api.tree(),
  },
  'docs.read': {
    permission: 'docs:read',
    call: (host, [root, path]) => {
      const readRoot = rootOf('docs.read', root)
      return host.api.readDoc(host.project, readRoot, pathOf('docs.read', readRoot, path, false))
    },
  },
  'docs.write': {
    permission: 'docs:write',
    call: async (host, [root, path, text]) => {
      const writtenRoot = rootOf('docs.write', root)
      await host.api.writeDoc(host.project, writtenRoot, pathOf('docs.write', writtenRoot, path, true), textOf('docs.write', 'text', text))
    },
  },
  'file.read': {
    permission: 'file',
    call: async (host) => {
      const { root, path, read } = fileOf('file.read', host)
      return { root, path, text: read() }
    },
  },
  'file.write': {
    permission: 'file',
    call: async (host, [text]) => fileOf('file.write', host).write(textOf('file.write', 'text', text)),
  },
  // A link that is a URL of its own is answered as written, for the page to load itself.
  'file.imageUrl': {
    permission: 'file',
    call: async (host, [link]) => {
      const { root, path } = fileOf('file.imageUrl', host)
      const written = textOf('file.imageUrl', 'link', link)
      const linked = resolveFrom(path, written)
      return linked === null ? written : host.api.imageDataUrl(host.project, root, pathOf('file.imageUrl', root, linked, false))
    },
  },
  // An extension's settings are its own, so reading them needs no permission; the person sets them in brood's Settings.
  'settings.read': {
    call: (host) => host.api.extensionSettings(host.source, host.extension),
  },
  // brood checks what is asked before any call goes out; the page sees the answer and never the key.
  decide: {
    permission: 'decide',
    call: (host, [decision]) => {
      if (typeof decision !== 'object' || decision === null || Array.isArray(decision))
        throw new Error(`decide takes { state, questions }, not ${JSON.stringify(decision)}.`)
      return host.api.decide(decision as DecisionRequest)
    },
  },
  generate: {
    permission: 'generate',
    call: (host, [generation]) => {
      if (typeof generation !== 'object' || generation === null || Array.isArray(generation))
        throw new Error(`generate takes { instructions, state, schema }, not ${JSON.stringify(generation)}.`)
      return host.api.generate(generation as GenerateRequest)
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
