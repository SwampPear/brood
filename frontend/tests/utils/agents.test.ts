import { describe, expect, it } from 'vitest'
import type { AgentRun } from '@/types/Agent'
import type { TreeEntry, TreeRoot } from '@/types/Tree'
import { agentNameOf, agentPathOf, agentTreeOf, runSummary, untitledName, withoutAgents } from '@/utils/agents/Agents'

describe('agentNameOf', () => {
  it('names a markdown file directly in the project’s agents folder, and no other', () => {
    expect(agentNameOf('project', 'agents/tidy up.md')).toBe('tidy up')
    for (const path of ['tidy.md', 'agents/deep/tidy.md', 'agents/tidy.txt', 'agents/.hidden.md', 'notes/agents/tidy.md'])
      expect(agentNameOf('project', path)).toBeNull()
    expect(agentNameOf('repo:site', 'agents/tidy.md')).toBeNull()
  })
})

describe('agentPathOf', () => {
  it('refuses a name no file directly in the folder can have', () => {
    expect(agentPathOf('tidy up')).toBe('agents/tidy up.md')
    for (const name of ['a/b', 'a\\b', 'a:b', '.hidden']) expect(() => agentPathOf(name)).toThrow('cannot name an agent')
  })
})

describe('untitledName', () => {
  it('counts past the names taken, whatever their case', () => {
    expect(untitledName([])).toBe('Untitled')
    expect(untitledName(['untitled', 'Untitled 2'])).toBe('Untitled 3')
  })
})

describe('the agents apart from the files', () => {
  const file = (path: string): TreeEntry => ({ kind: 'file', path, name: path.split('/').at(-1)! })
  const treeWith = (...children: TreeEntry[]): TreeRoot => ({
    root: 'project',
    label: 'handbook',
    branch: null,
    entries: [{ kind: 'dir', path: 'agents', name: 'agents', children }, file('plan.md')],
  })

  it('are a tree of their own, and their folder is left out of the files', () => {
    const tree = treeWith(file('agents/tidy.md'))
    expect(agentTreeOf([tree]).entries).toEqual([file('agents/tidy.md')])
    expect(withoutAgents(tree).entries).toEqual([file('plan.md')])
  })

  it('leave the folder among the files while it holds anything else', () => {
    const left = withoutAgents(treeWith(file('agents/tidy.md'), file('agents/notes.txt'))).entries[0]
    expect(left.children).toEqual([file('agents/notes.txt')])
  })

  it('are only the project’s, so a repo’s folder of that name stays', () => {
    const repo = { ...treeWith(file('agents/tidy.md')), root: 'repo:site' }
    expect(agentTreeOf([repo]).entries).toEqual([])
    expect(withoutAgents(repo)).toBe(repo)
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
