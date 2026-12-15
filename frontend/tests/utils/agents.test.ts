import { describe, expect, it } from 'vitest'
import type { AgentRun } from '@/types/Agent'
import { agentNameOf, runSummary } from '@/utils/agents/Agents'

describe('agentNameOf', () => {
  it('names a markdown file directly in the project’s agents folder, and no other', () => {
    expect(agentNameOf('project', 'agents/tidy up.md')).toBe('tidy up')
    for (const path of ['tidy.md', 'agents/deep/tidy.md', 'agents/tidy.txt', 'agents/.hidden.md', 'notes/agents/tidy.md'])
      expect(agentNameOf('project', path)).toBeNull()
    expect(agentNameOf('repo:site', 'agents/tidy.md')).toBeNull()
  })
})

describe('runSummary', () => {
  const run: AgentRun = {
    agent: 'tidy',
    session: 's',
    terminalAgent: 'claude',
    model: null,
    startedAt: 0,
    endedAt: null,
    outcome: 'running',
    error: null,
    note: null,
  }

  it('says how long a run that is over took', () => {
    expect(runSummary(run)).toMatch(/^running, started [^,]+, \S+/)
    expect(runSummary(run)).not.toContain('after')
    expect(runSummary({ ...run, outcome: 'ended', endedAt: 42_000 })).toMatch(/, after 42s$/)
    expect(runSummary({ ...run, outcome: 'failed', endedAt: 180_000 })).toMatch(/^failed, .*, after 3m$/)
  })
})
