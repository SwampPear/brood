import { describe, expect, it } from 'vitest'
import type { AgentRun } from '@/types/Agent'
import type { MenuAction, MenuBranch, MenuSection } from '@/types/Menu'
import { runSummary } from '@/utils/agents/Agents'
import { namedMenuOf } from '@/utils/core/Menus'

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

  it('says no length for an interrupted run, whose end is only a guess', () => {
    expect(runSummary({ ...run, outcome: 'interrupted', endedAt: 42_000 })).not.toContain('after')
  })
})

describe('namedMenuOf', () => {
  const labelsOf = (section: MenuSection) => section.actions.map((entry) => entry.label)

  it('makes each folder of an agent path a submenu, folders first', () => {
    const chosen: string[] = []
    const [top] = namedMenuOf(['tidy', 'ops/sweep', 'ops/nightly/backup'], 'ops/sweep', (name) => chosen.push(name))
    expect(labelsOf(top)).toEqual(['ops', 'tidy'])
    const ops = top.actions[0] as MenuBranch
    expect(labelsOf(ops.sections[0])).toEqual(['nightly', 'sweep'])
    const sweep = ops.sections[0].actions[1] as MenuAction
    expect(sweep.selected).toBe(true)
    const backup = (ops.sections[0].actions[0] as MenuBranch).sections[0].actions[0] as MenuAction
    backup.onSelect()
    expect(chosen).toEqual(['ops/nightly/backup'])
  })
})
