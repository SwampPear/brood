import { describe, expect, it } from 'vitest'
import type { OpenTabs } from '@/types/Tab'
import type { TreeRoot } from '@/types/Tree'
import {
  NO_TABS,
  docTab,
  inboxTab,
  parseStoredTabs,
  projectSettingsTab,
  settingsTab,
  terminalRootOf,
  terminalTab,
  watchingTab,
  withFileMoved,
  withProjectMoved,
  withTabMoved,
  withTabOpened,
  withTabPicked,
  withTabsClosed,
  withTabsPruned,
  withTerminalLaidOut,
} from '@/utils/tabs/Tabs'

const P = '/p'
const a = docTab('project', 'a.md')
const b = docTab('project', 'b.md')
const c = docTab('repo:site', 'src/c.rs')
const opened = (...tabs: (typeof a)[]) => tabs.reduce((open, tab) => withTabOpened(open, P, tab), NO_TABS)
const ids = (open: OpenTabs) => (open.tabsByProject[P] ?? []).map((tab) => tab.id)

describe('withTabOpened', () => {
  it('appends the tab and shows it', () => {
    const open = opened(a, b)
    expect(ids(open)).toEqual([a.id, b.id])
    expect(open.activeByProject[P]).toBe(b.id)
  })

  it('shows the tab already open for that file instead of adding another', () => {
    const open = withTabOpened(opened(a, b), P, a)
    expect(ids(open)).toEqual([a.id, b.id])
    expect(open.activeByProject[P]).toBe(a.id)
  })

  it('keeps each project’s tabs apart', () => {
    const open = withTabOpened(opened(a), '/q', b)
    expect(ids(open)).toEqual([a.id])
    expect(open.tabsByProject['/q']).toEqual([b])
  })
})

describe('withTabPicked', () => {
  it('shows a tab that is open and ignores one that is not', () => {
    expect(withTabPicked(opened(a, b), P, a.id).activeByProject[P]).toBe(a.id)
    expect(withTabPicked(opened(a, b), P, 'x')).toEqual(opened(a, b))
  })
})

describe('withTabsClosed', () => {
  it('shows the tab after the one closed on show', () => {
    expect(withTabsClosed(withTabPicked(opened(a, b, c), P, b.id), P, [b.id]).activeByProject[P]).toBe(c.id)
  })

  it('shows the one before when the last is closed', () => {
    expect(withTabsClosed(opened(a, b, c), P, [c.id]).activeByProject[P]).toBe(b.id)
  })

  it('leaves the tab on show when another closes', () => {
    const open = withTabsClosed(opened(a, b, c), P, [a.id])
    expect(ids(open)).toEqual([b.id, c.id])
    expect(open.activeByProject[P]).toBe(c.id)
  })

  it('skips the other tabs closing with it, and shows none when all close', () => {
    expect(withTabsClosed(withTabPicked(opened(a, b, c), P, a.id), P, [a.id, b.id]).activeByProject[P]).toBe(c.id)
    expect(withTabsClosed(opened(a, b), P, [a.id, b.id]).activeByProject[P]).toBeNull()
  })
})

describe('withTabMoved', () => {
  it('places a tab before or after another', () => {
    expect(ids(withTabMoved(opened(a, b, c), P, c.id, a.id, 'before'))).toEqual([c.id, a.id, b.id])
    expect(ids(withTabMoved(opened(a, b, c), P, a.id, c.id, 'after'))).toEqual([b.id, c.id, a.id])
  })

  it('does nothing for a tab that is not there', () => {
    expect(withTabMoved(opened(a, b), P, 'x', a.id, 'before')).toEqual(opened(a, b))
  })
})

describe('withTabsPruned', () => {
  const roots: TreeRoot[] = [
    { root: 'project', label: 'handbook', entries: [{ kind: 'file', path: 'a.md', name: 'a.md' }] },
    {
      root: 'repo:site',
      label: 'site',
      entries: [{ kind: 'dir', path: 'src', name: 'src', children: [{ kind: 'file', path: 'src/c.rs', name: 'c.rs' }] }],
    },
  ]

  it('keeps tabs whose file is there and closes the rest', () => {
    const open = withTabsPruned(opened(a, b, c), P, roots)
    expect(ids(open)).toEqual([a.id, c.id])
    expect(open.activeByProject[P]).toBe(c.id)
  })

  it('leaves the state itself when every file is there', () => {
    const open = opened(a, c)
    expect(withTabsPruned(open, P, roots)).toBe(open)
  })
})

describe('parseStoredTabs', () => {
  it('reads what it wrote', () => {
    const open = opened(a, b)
    expect(parseStoredTabs(JSON.stringify(open))).toEqual(open)
  })

  it('answers no tabs for anything malformed', () => {
    expect(parseStoredTabs(null)).toEqual(NO_TABS)
    expect(parseStoredTabs('{')).toEqual(NO_TABS)
    expect(parseStoredTabs('{"tabsByProject":1,"activeByProject":{}}')).toEqual(NO_TABS)
  })

  it('drops a tab of a shape it does not know and an active id that is not open', () => {
    const stored = JSON.stringify({ tabsByProject: { [P]: [a, { kind: 'terminal', id: 't' }] }, activeByProject: { [P]: 'terminal' } })
    expect(parseStoredTabs(stored)).toEqual({ tabsByProject: { [P]: [a] }, activeByProject: { [P]: null } })
  })
})

describe('the settings tab', () => {
  const root: TreeRoot = { root: 'project', entries: [{ kind: 'file', name: 'a.md', path: 'a.md' }] } as TreeRoot

  it('opens once and is shown again, not added again', () => {
    const open = withTabOpened(withTabOpened(opened(a), P, settingsTab()), P, settingsTab())
    expect(ids(open)).toEqual([a.id, 'settings'])
    expect(open.activeByProject[P]).toBe('settings')
  })

  it('stays when the tree has no file for it', () => {
    const open = withTabsPruned(withTabOpened(opened(a), P, settingsTab()), P, [root])
    expect(ids(open)).toEqual([a.id, 'settings'])
  })

  it('is read back from storage', () => {
    const open = withTabOpened(NO_TABS, P, settingsTab())
    expect(parseStoredTabs(JSON.stringify(open))).toEqual(open)
  })
})

describe('a renamed file', () => {
  it('keeps its tab where it was, and on show if it was', () => {
    const open = [docTab('project', 'a.md'), docTab('project', 'b.md'), docTab('project', 'c.md')].reduce(
      (tabs, tab) => withTabOpened(tabs, P, tab),
      NO_TABS,
    )
    const moved = withFileMoved(withTabPicked(open, P, 'project:b.md'), P, 'project', 'b.md', 'd.md')
    expect(moved.tabsByProject[P].map((tab) => tab.id)).toEqual(['project:a.md', 'project:d.md', 'project:c.md'])
    expect(moved.activeByProject[P]).toBe('project:d.md')
    expect(withFileMoved(open, P, 'project', 'b.md', 'd.md').activeByProject[P]).toBe('project:c.md')
  })
})

describe('a terminal tab', () => {
  it('keeps its panes in storage, loses its agent with the agent’s pane, and goes with the last', () => {
    const agent = withTabOpened(NO_TABS, P, terminalTab('one', 'project', 'codex'))
    const split = withTerminalLaidOut(agent, P, 'one', (layout) => ({ direction: 'right', ratio: 0.5, first: layout, second: 'two' }))
    expect(parseStoredTabs(JSON.stringify(split))).toEqual(split)
    const left = withTerminalLaidOut(split, P, 'one', () => 'two')
    expect(left.tabsByProject[P]).toEqual([{ kind: 'terminal', id: 'one', root: 'project', layout: 'two' }])
    expect(withTerminalLaidOut(left, P, 'one', () => null).tabsByProject[P]).toEqual([])
  })

  it('that watches a shell comes back as it was, and is not added beside the tab the shell has already', () => {
    const watching = withTabOpened(NO_TABS, P, watchingTab('a-shell', 'tidy'))
    expect(parseStoredTabs(JSON.stringify(watching))).toEqual(watching)
    const own = withTabOpened(NO_TABS, P, terminalTab('a-shell', 'project', 'codex'))
    expect(withTabOpened(own, P, watchingTab('a-shell', 'codex#1'))).toEqual(own)
  })

  it('comes back from storage as the agent it was opened as, and not as one there is no more', () => {
    const agent = withTabOpened(NO_TABS, P, terminalTab('a-shell', 'project', 'codex'))
    expect(parseStoredTabs(JSON.stringify(agent))).toEqual(agent)
    expect(parseStoredTabs(JSON.stringify(agent).replace('codex', 'gone')).tabsByProject[P]).toEqual([])
  })

  const open = withTabOpened(opened(a), P, terminalTab('one-shell', 'repo:gone'))

  it('stays when the tree has no root for it, since closing it would end its shell', () => {
    expect(ids(withTabsPruned(open, P, [{ root: 'project', label: 'p', entries: [{ kind: 'file', name: 'a.md', path: 'a.md' }] }]))).toEqual([
      a.id,
      'one-shell',
    ])
  })

  it('is read back from storage', () => {
    expect(parseStoredTabs(JSON.stringify(open))).toEqual(open)
  })

  it("opens in the project's first repo, or in its folder when it has none", () => {
    const tree = (name: string) => ({ root: name, label: name, entries: [] })
    expect(terminalRootOf([tree('project'), tree('repo:api'), tree('repo:site')])).toBe('repo:api')
    expect(terminalRootOf([tree('project')])).toBe('project')
  })
})

describe('the inbox tab', () => {
  it('is read back from storage', () => {
    const open = withTabOpened(NO_TABS, P, inboxTab())
    expect(parseStoredTabs(JSON.stringify(open))).toEqual(open)
  })
})

describe('withProjectMoved', () => {
  const open = withTabOpened(withTabOpened(NO_TABS, P, a), P, projectSettingsTab())

  it('carries the tabs and the one on show to the renamed folder', () => {
    const moved = withProjectMoved(open, P, '/q')
    expect(moved.tabsByProject['/q']?.map((tab) => tab.id)).toEqual([a.id, 'project-settings'])
    expect(moved.activeByProject['/q']).toBe('project-settings')
    expect(moved.tabsByProject[P]).toBeUndefined()
  })

  it('drops them with a deleted project', () => {
    expect(withProjectMoved(open, P, null)).toEqual(NO_TABS)
  })

  it('reads the project settings tab back from storage', () => {
    expect(parseStoredTabs(JSON.stringify(open))).toEqual(open)
  })
})
