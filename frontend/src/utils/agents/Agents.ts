import type { AgentRun } from '@/types/Agent'
import type { NamedFiles } from '@/types/NamedFiles'

export const AGENT_FILES: NamedFiles = {
  folder: 'agents',
  label: 'Agents',
  newLabel: 'New Agent',
  deleteLabel: 'Delete Agent',
  noun: 'an agent',
  icon: 'bolt',
  newText: '---\nterminalAgent: claude\n---\n',
}

const MINUTE = 60_000

function lasted(milliseconds: number): string {
  if (milliseconds < MINUTE) return `${Math.round(milliseconds / 1000)}s`
  return `${Math.round(milliseconds / MINUTE)}m`
}

// How a run of an agent or of an automation went, in a line.
export function runSummary(run: Pick<AgentRun, 'outcome' | 'startedAt' | 'endedAt'>): string {
  const started = new Date(run.startedAt).toLocaleString(undefined, { dateStyle: 'short', timeStyle: 'short' })
  // An interrupted run's end is only the last moment its log held, so how long it lasted is not known.
  if (run.endedAt === null || run.outcome === 'interrupted') return `${run.outcome}, started ${started}`
  return `${run.outcome}, started ${started}, after ${lasted(run.endedAt - run.startedAt)}`
}
