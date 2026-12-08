import type { DocRef } from '@/types/Doc'

// Typing whose save has not landed, by project, root and path, so closing its tab or the page does not lose it: the document opens with it again and saves it.
const KEY = 'brood.unsaved'

export interface DocPlace extends DocRef {
  project: string
}

const keyOf = ({ project, root, path }: DocPlace) => JSON.stringify([project, root, path])

function stashed(): Record<string, string> {
  try {
    const stored: unknown = JSON.parse(localStorage.getItem(KEY) ?? '{}')
    if (typeof stored !== 'object' || stored === null || Array.isArray(stored)) return {}
    return Object.fromEntries(Object.entries(stored).filter((entry): entry is [string, string] => typeof entry[1] === 'string'))
  } catch {
    return {}
  }
}

function keep(texts: Record<string, string>) {
  try {
    localStorage.setItem(KEY, JSON.stringify(texts))
  } catch {}
}

export const unsavedTextOf = (place: DocPlace): string | null => stashed()[keyOf(place)] ?? null

export function stashUnsavedText(place: DocPlace, text: string) {
  keep({ ...stashed(), [keyOf(place)]: text })
}

export function forgetUnsavedText(place: DocPlace) {
  const { [keyOf(place)]: _forgotten, ...rest } = stashed()
  keep(rest)
}
