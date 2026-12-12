import { broodApi } from '@/api/BroodApi'
import { readStored, writeStored } from '@/utils/core/Stored'

// The shells this browser believes are still running, by name. A reload cannot otherwise tell a pane handed a new shell whether it never had one or just lost one.
const KEY = 'brood.shells'
const LIMIT = 200

function knownShells(): string[] {
  const stored = readStored(KEY)
  return Array.isArray(stored) ? stored.filter((name): name is string => typeof name === 'string') : []
}

const keep = (names: string[]) => writeStored(KEY, names.slice(-LIMIT))

export const isShellExpected = (name: string) => knownShells().includes(name)

export function rememberShell(name: string) {
  const names = knownShells()
  if (!names.includes(name)) keep([...names, name])
}

export function forgetShell(name: string) {
  keep(knownShells().filter((known) => known !== name))
}

// Its failure is dropped: a shell already gone answers without failing, so only a backend out of reach fails, and the tab or panel that asked is gone with nowhere left to say so.
export function endShell(name: string) {
  forgetShell(name)
  void broodApi.closeTerminal(name).catch(() => {})
}
