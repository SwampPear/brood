import { describe, expect, it } from 'vitest'
import type { Tab } from '@/types/Tab'
import { mostUrgentOf, rootStatuses, withTerminalChange } from '@/utils/terminal/TerminalStates'

const terminal = (id: string, root?: Tab['root']): Tab => ({ kind: 'terminal', id, ...(root && { root }) })

describe('terminal states', () => {
  it('shows each root the state that most needs the person, and counts the rest', () => {
    const tabs: Tab[] = [
      terminal('terminal:1', 'repo:api:feature'),
      terminal('terminal:2', 'repo:api:feature'),
      terminal('terminal:3', 'repo:api:feature'),
      terminal('terminal:4', 'repo:api'),
    ]
    const states = { 'terminal:1': 'working', 'terminal:2': 'waiting', 'terminal:4': 'working' } as const
    expect(rootStatuses(tabs, states, [])).toEqual({
      'repo:api:feature': { state: 'waiting', label: '1 waiting, 1 working, 1 idle' },
      'repo:api': { state: 'working', label: '1 working' },
    })
  })

  it('counts every pane of a split tab, and shows the tab the most urgent', () => {
    const tab: Tab = {
      kind: 'terminal',
      id: 'terminal:1',
      root: 'repo:api',
      layout: { direction: 'down', ratio: 0.5, first: 'terminal:2', second: 'terminal:3' },
    }
    const states = { 'terminal:2': 'working', 'terminal:3': 'waiting' } as const
    expect(rootStatuses([tab], states, [])).toEqual({ 'repo:api': { state: 'waiting', label: '1 waiting, 1 working' } })
    expect(mostUrgentOf(states, ['terminal:2', 'terminal:3'])).toBe('waiting')
    expect(mostUrgentOf({}, ['terminal:2'])).toBe('idle')
  })

  it('leaves out terminals with no root, and documents', () => {
    const tabs: Tab[] = [terminal('terminal:1'), { kind: 'doc', id: 'doc:1', root: 'repo:api', path: 'a.md' }]
    expect(rootStatuses(tabs, { 'terminal:1': 'working' }, [])).toEqual({})
  })

  it('counts a bottom panel’s shell with its checkout’s tabs once it has been heard from', () => {
    const panelSessions = [
      { root: 'repo:api:feature', session: 'panel:1' },
      { root: 'repo:api:feature', session: 'panel:1:claude' },
      { root: 'repo:api', session: 'panel:2' },
    ] as const
    expect(rootStatuses([terminal('terminal:1', 'repo:api:feature')], { 'panel:1:claude': 'waiting' }, [...panelSessions])).toEqual({
      'repo:api:feature': { state: 'waiting', label: '1 waiting, 1 idle' },
    })
  })

  it('forgets a terminal that is gone, so a new one under its name starts idle', () => {
    const states = withTerminalChange({ 'terminal:3': 'waiting' }, 'terminal:4', 'working')
    expect(withTerminalChange(states, 'terminal:3', 'gone')).toEqual({ 'terminal:4': 'working' })
    expect(rootStatuses([terminal('terminal:3', 'repo:api')], withTerminalChange(states, 'terminal:3', 'gone'), [])).toEqual({
      'repo:api': { state: 'idle', label: '1 idle' },
    })
  })
})
