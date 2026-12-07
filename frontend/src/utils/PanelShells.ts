export const newPanelShell = () => `panel:${crypto.randomUUID()}`

export function parseStoredPanelShells(stored: string | null): Record<string, string> {
  try {
    const parsed: unknown = JSON.parse(stored ?? 'null')
    if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) return {}
    return Object.fromEntries(Object.entries(parsed).filter((entry): entry is [string, string] => typeof entry[1] === 'string'))
  } catch {
    return {}
  }
}
