// The shells this browser believes are still running, by name. A reload cannot otherwise tell a pane handed a new shell whether it never had one or just lost one.
const KEY = 'brood.shells'
const LIMIT = 200

function knownShells(): string[] {
  try {
    const stored: unknown = JSON.parse(localStorage.getItem(KEY) ?? '[]')
    return Array.isArray(stored) ? stored.filter((name): name is string => typeof name === 'string') : []
  } catch {
    return []
  }
}

function keep(names: string[]) {
  try {
    localStorage.setItem(KEY, JSON.stringify(names.slice(-LIMIT)))
  } catch {}
}

export const isShellExpected = (name: string) => knownShells().includes(name)

export function rememberShell(name: string) {
  const names = knownShells()
  if (!names.includes(name)) keep([...names, name])
}

export function forgetShell(name: string) {
  keep(knownShells().filter((known) => known !== name))
}

export const panelShell = (project: string) => `panel:${project}`
