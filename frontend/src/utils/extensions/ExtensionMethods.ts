import type { Extension } from '@/types/Extension'
import type { Theme } from '@/types/Theme'
import { postJson } from '@/utils/core/Api'
import { messageOf } from '@/utils/core/Errors'

// What a page is answered from: the file it was opened on, whose text is the tab's own, and the theme it is painted in.
export interface ExtensionHost {
  extension: Extension
  theme: Theme
  file: { root: string; path: string; read: () => string; write: (text: string) => void }
}

interface ExtensionRequest {
  id: number
  method: string
  params: unknown[]
}

export type ExtensionAnswer = { id: number; result: unknown } | { id: number; error: string }

export const paintOf = ({ scheme, colors }: Theme) => ({ theme: scheme, colors })

const METHODS: Record<string, (host: ExtensionHost, params: unknown[]) => unknown> = {
  context: ({ theme }) => paintOf(theme),
  'settings.read': ({ extension }) => Object.fromEntries(extension.settings.map((setting) => [setting.id, setting.default])),
  'file.read': ({ file }) => ({ root: file.root, path: file.path, text: file.read() }),
  'file.write': ({ file }, [text]) => {
    if (typeof text !== 'string') throw new Error(`file.write takes the text as a string, not ${JSON.stringify(text)}.`)
    file.write(text)
  },
  // The daemon checks what is asked before it goes out, and the page sees the answer and never the key.
  decide: (_, [decision]) => postJson('/api/decide', decision ?? null),
  generate: (_, [generation]) => postJson('/api/generate', generation ?? null),
}

export function requestOf(data: unknown): ExtensionRequest | null {
  if (typeof data !== 'object' || data === null) return null
  const { brood, id, method, params } = data as Record<string, unknown>
  if (brood !== 1 || typeof id !== 'number' || typeof method !== 'string' || !Array.isArray(params)) return null
  return { id, method, params }
}

export async function answerOf(host: ExtensionHost, { id, method, params }: ExtensionRequest): Promise<ExtensionAnswer> {
  if (!Object.hasOwn(METHODS, method)) return { id, error: `brood has no method ${method}.` }
  try {
    return { id, result: await METHODS[method](host, params) }
  } catch (error) {
    return { id, error: messageOf(error) }
  }
}
