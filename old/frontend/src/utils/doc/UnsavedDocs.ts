import type { DocRef } from '@/types/Doc'
import { isRecord, withoutKey } from '@/utils/core/Records'
import { readStored, writeStored } from '@/utils/core/Stored'

// Typing whose save has not landed, by project, root and path, so closing its tab or the page does not lose it.
// Each keeps the text that was on disk when it was typed, so it is put back only over that same text and never over a write made since.
const KEY = 'brood.unsaved'

export interface DocPlace extends DocRef {
  project: string
}

interface UnsavedText {
  text: string
  typedOver: string
}

const keyOf = ({ project, root, path }: DocPlace) => JSON.stringify([project, root, path])

const isUnsavedText = (value: unknown): value is UnsavedText =>
  isRecord(value) && typeof value.text === 'string' && typeof value.typedOver === 'string'

function stashed(): Record<string, UnsavedText> {
  const stored = readStored(KEY)
  if (!isRecord(stored)) return {}
  return Object.fromEntries(Object.entries(stored).filter((entry): entry is [string, UnsavedText] => isUnsavedText(entry[1])))
}

const keep = (texts: Record<string, UnsavedText>) => writeStored(KEY, texts)

export const unsavedTextOf = (place: DocPlace): UnsavedText | null => stashed()[keyOf(place)] ?? null

export const stashUnsavedText = (place: DocPlace, unsaved: UnsavedText): boolean => keep({ ...stashed(), [keyOf(place)]: unsaved })

export function forgetUnsavedText(place: DocPlace) {
  keep(withoutKey(stashed(), keyOf(place)))
}
