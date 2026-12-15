import type { AgentRun } from '@/types/Agent'
import { PROJECT_ROOT } from '@/types/Tree'

const AGENT_FILE = /^agents\/([^/.][^/]*)\.md$/

// The agent a file of the project is, or null for any other file.
export const agentNameOf = (root: string, path: string) => (root === PROJECT_ROOT ? (AGENT_FILE.exec(path)?.[1] ?? null) : null)

const MINUTE = 60_000

function lasted(milliseconds: number): string {
  if (milliseconds < MINUTE) return `${Math.round(milliseconds / 1000)}s`
  return `${Math.round(milliseconds / MINUTE)}m`
}

// How a run went, in a line.
export function runSummary(run: AgentRun): string {
  const started = new Date(run.startedAt).toLocaleString(undefined, { dateStyle: 'short', timeStyle: 'short' })
  if (run.endedAt === null) return `${run.outcome}, started ${started}`
  return `${run.outcome}, started ${started}, after ${lasted(run.endedAt - run.startedAt)}`
}
