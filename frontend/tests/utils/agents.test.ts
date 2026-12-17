import { describe, expect, it } from 'vitest'
import type { AgentRun } from '@/types/Agent'
import { runSummary } from '@/utils/agents/Agents'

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
