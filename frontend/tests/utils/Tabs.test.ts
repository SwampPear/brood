import { describe, expect, it } from 'vitest'
import type { Tab } from '@/types/Tab'
import {
  NO_TABS,
  nextTerminalId,
  parseStoredTabs,
  withScopeRemoved,
  withScopeRenamed,
  withTabOpened,
  withTabPicked,
  withTabsClosed,
} from '@/utils/Tabs'

const terminal = (id: string): Tab => ({ kind: 'terminal', id })
const ids = (tabs: Tab[] | undefined) => tabs?.map((tab) => tab.id)
const three = ['terminal:1', 'terminal:2', 'terminal:3'].reduce((tabs, id) => withTabOpened(tabs, 'p', terminal(id)), NO_TABS)

describe('tabs', () => {
  it('opens a tab at the end and shows it', () => {
    expect(ids(three.tabsByScope.p)).toEqual(['terminal:1', 'terminal:2', 'terminal:3'])
    expect(three.activeByScope.p).toBe('terminal:3')
  })

  it('shows a tab already open rather than opening it twice', () => {
    const again = withTabOpened(three, 'p', terminal('terminal:1'))
    expect(ids(again.tabsByScope.p)).toEqual(['terminal:1', 'terminal:2', 'terminal:3'])
    expect(again.activeByScope.p).toBe('terminal:1')
  })

  it('counts terminal ids across every scope, so no two shells share a name', () => {
    const elsewhere = withTabOpened(three, 'q', terminal('terminal:7'))
    expect(nextTerminalId(elsewhere)).toBe('terminal:8')
    expect(nextTerminalId(NO_TABS)).toBe('terminal:1')
  })

  it('shows the next tab when the one on show closes, or the one before it at the end', () => {
    const middle = withTabsClosed(withTabPicked(three, 'p', 'terminal:2'), 'p', ['terminal:2'])
    expect(middle.activeByScope.p).toBe('terminal:3')
    const last = withTabsClosed(three, 'p', ['terminal:3'])
    expect(last.activeByScope.p).toBe('terminal:2')
    expect(withTabsClosed(three, 'p', ids(three.tabsByScope.p)!).activeByScope.p).toBeNull()
  })

  it('keeps the tab on show when another one closes', () => {
    expect(withTabsClosed(three, 'p', ['terminal:1']).activeByScope.p).toBe('terminal:3')
  })

  it('leaves other scopes alone', () => {
    const both = withTabOpened(three, 'q', terminal('terminal:4'))
    expect(ids(withTabsClosed(both, 'p', ['terminal:3']).tabsByScope.q)).toEqual(['terminal:4'])
  })

  it('moves a renamed scope’s tabs, and the one on show, to its new name', () => {
    const moved = withScopeRenamed(withTabPicked(three, 'p', 'terminal:2'), 'p', 'renamed')
    expect(moved.tabsByScope.p).toBeUndefined()
    expect(ids(moved.tabsByScope.renamed)).toEqual(['terminal:1', 'terminal:2', 'terminal:3'])
    expect(moved.activeByScope.renamed).toBe('terminal:2')
  })

  it('forgets a removed scope and leaves the others', () => {
    const both = withTabOpened(three, 'q', terminal('terminal:4'))
    const removed = withScopeRemoved(both, 'p')
    expect(removed.tabsByScope.p).toBeUndefined()
    expect(removed.activeByScope.p).toBeUndefined()
    expect(ids(removed.tabsByScope.q)).toEqual(['terminal:4'])
  })

  it('reads a store it cannot parse as no tabs, and drops tabs of no kind it knows', () => {
    expect(parseStoredTabs(null)).toEqual(NO_TABS)
    expect(parseStoredTabs('{not json')).toEqual(NO_TABS)
    expect(parseStoredTabs('[]')).toEqual(NO_TABS)
    expect(parseStoredTabs(JSON.stringify(three))).toEqual(three)
    const stray = { tabsByScope: { p: ['terminal:1', { kind: 'nope', id: 'x' }, terminal('terminal:2')] }, activeByScope: {} }
    expect(ids(parseStoredTabs(JSON.stringify(stray)).tabsByScope.p)).toEqual(['terminal:2'])
  })

  it('keeps an agent tab as one, whichever agent it names, and drops one whose agent is not a name', () => {
    const agentTab: Tab = { kind: 'terminal', id: 'terminal:4', agent: 'claude' }
    const unknownAgent: Tab = { kind: 'terminal', id: 'terminal:5', agent: 'gone' }
    const stored = { tabsByScope: { p: [agentTab, unknownAgent, { kind: 'terminal', id: 'terminal:6', agent: 7 }] }, activeByScope: {} }
    expect(parseStoredTabs(JSON.stringify(stored)).tabsByScope.p).toEqual([agentTab, unknownAgent])
  })
})
