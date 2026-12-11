// Null for anything that does not parse, so a reader only has to check the shape it wants.
export function parseStored(stored: string | null): unknown {
  try {
    return JSON.parse(stored ?? 'null')
  } catch {
    return null
  }
}

export const readStored = (key: string) => parseStored(localStorage.getItem(key))

// False when the browser would not hold it, which is usually its storage being full.
export function writeStored(key: string, value: unknown): boolean {
  try {
    localStorage.setItem(key, JSON.stringify(value))
    return true
  } catch {
    return false
  }
}
