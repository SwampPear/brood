import type { DocRef } from '@/types/Doc'

// Typing whose save has not landed, by project, root and path, so closing its tab or the page does not lose it.
// Each keeps the text that was on disk when it was typed, so it is put back only over that same text and never over a write made since.
const KEY = 'brood.unsaved'

export interface DocPlace extends DocRef {
  project: string
}

export interface UnsavedText {
  text: string
  typedOver: string
}

const keyOf = ({ project, root, path }: DocPlace) => JSON.stringify([project, root, path])

const isUnsavedText = (value: unknown): value is UnsavedText =>
  typeof value === 'object' &&
  value !== null &&
  typeof (value as UnsavedText).text === 'string' &&
  typeof (value as UnsavedText).typedOver === 'string'

function stashed(): Record<string, UnsavedText> {
  try {
    const stored: unknown = JSON.parse(localStorage.getItem(KEY) ?? '{}')
    if (typeof stored !== 'object' || stored === null || Array.isArray(stored)) return {}
    return Object.fromEntries(Object.entries(stored).filter((entry): entry is [string, UnsavedText] => isUnsavedText(entry[1])))
  } catch {
    return {}
  }
}

// False when the browser would not hold it, which is usually its storage being full.
function keep(texts: Record<string, UnsavedText>): boolean {
  try {
    localStorage.setItem(KEY, JSON.stringify(texts))
    return true
  } catch {
    return false
  }
}

export const unsavedTextOf = (place: DocPlace): UnsavedText | null => stashed()[keyOf(place)] ?? null

export const stashUnsavedText = (place: DocPlace, unsaved: UnsavedText): boolean => keep({ ...stashed(), [keyOf(place)]: unsaved })

export function forgetUnsavedText(place: DocPlace) {
  const { [keyOf(place)]: _forgotten, ...rest } = stashed()
  keep(rest)
}
