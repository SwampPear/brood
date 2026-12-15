import { describe, expect, it } from 'vitest'
import type { DocRoot } from '@/types/Doc'
import type { ExtensionTab, Tab } from '@/types/Tab'
import {
  NO_TABS,
  tabsRemoved,
  nextTerminalId,
  newTerminalTab,
  withRepoTabsRenamed,
  withDocOpened,
  withAgentOpened,
  withAgentRenamed,
  withInboxOpened,
  withNamedTabOpened,
  withNamedTabRenamed,
  withDocsMoved,
  withExtensionOpened,
  parseStoredTabs,
  withScopeRenamed,
  withScopesRemoved,
  tabsShownIn,
  terminalRootOf,
  withRootSelected,
  rootOnShow,
  selectedRootOf,
  withTabMoved,
  withTabOpened,
  withTabPicked,
  withTabsClosed,
  withTerminalPaneClosed,
  withTerminalSplit,
  withTerminalSplitResized,
} from '@/utils/tabs/Tabs'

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
    const removed = withScopesRemoved(both, ['p'])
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

  it("keeps a document's tab whether it is in the project's notes, a repo or a worktree, and drops one of no root it knows", () => {
    const docs: Tab[] = [
      { kind: 'doc', id: 'doc:1', root: 'project', path: 'note.md' },
      { kind: 'doc', id: 'doc:2', root: 'repo:api', path: 'a.md' },
      { kind: 'doc', id: 'doc:3', root: 'repo:api:feature', path: 'a.md' },
    ]
    const stored = {
      tabsByScope: { p: [...docs, { kind: 'doc', id: 'doc:4', root: 'elsewhere', path: 'a.md' }, { kind: 'doc', id: 'doc:5' }] },
      activeByScope: {},
    }
    expect(parseStoredTabs(JSON.stringify(stored)).tabsByScope.p).toEqual(docs)
  })

  it('opens a document once, numbered rather than named for its path', () => {
    const opened = withDocOpened(three, 'p', { root: 'repo:api', path: 'a.md' })
    const again = withDocOpened(withTabPicked(opened, 'p', 'terminal:1'), 'p', { root: 'repo:api', path: 'a.md' })
    expect(ids(again.tabsByScope.p)).toEqual(['terminal:1', 'terminal:2', 'terminal:3', 'doc:1'])
    expect(again.activeByScope.p).toBe('doc:1')
  })

  it('follows a renamed agent, keeping its tab and the one on show', () => {
    const opened = withAgentOpened(three, 'p', 'Untitled')
    const renamed = withAgentRenamed(opened, 'p', 'Untitled', 'triage')
    expect(renamed.tabsByScope.p?.at(-1)).toEqual({ kind: 'agent', id: 'agent:1', name: 'triage' })
    expect(renamed.activeByScope.p).toBe('agent:1')
  })

  it('opens an automation once, follows it when renamed, and shows it whichever checkout is on show', () => {
    const opened = withNamedTabOpened(withNamedTabOpened(three, 'p', 'automation', 'nightly'), 'p', 'automation', 'nightly')
    const renamed = withNamedTabRenamed(opened, 'p', 'automation', 'nightly', 'daily')
    expect(renamed.tabsByScope.p?.at(-1)).toEqual({ kind: 'automation', id: 'automation:1', name: 'daily' })
    expect(renamed.tabsByScope.p).toHaveLength(4)
    expect(tabsShownIn(renamed.tabsByScope.p ?? [], 'repo:other').map((tab) => tab.id)).toContain('automation:1')
  })

  it('opens the inbox once, and shows it whichever checkout is on show', () => {
    const opened = withInboxOpened(withInboxOpened(three, 'p'), 'p')
    expect(opened.tabsByScope.p?.at(-1)).toEqual({ kind: 'inbox', id: 'inbox:1' })
    expect(opened.tabsByScope.p).toHaveLength(4)
    expect(opened.activeByScope.p).toBe('inbox:1')
    expect(tabsShownIn(opened.tabsByScope.p ?? [], 'repo:other').map((tab) => tab.id)).toContain('inbox:1')
  })

  it('follows a document moved, or the folder it is in, and keeps its tab', () => {
    const opened = ['notes/a.md', 'b.md'].reduce((tabs, path) => withDocOpened(tabs, 'p', { root: 'repo:api', path }), NO_TABS)
    const moved = withDocsMoved(opened, 'p', { kind: 'moved', root: 'repo:api', from: 'notes', to: 'archive' })
    expect(moved.tabsByScope.p).toEqual([
      { kind: 'doc', id: 'doc:1', root: 'repo:api', path: 'archive/a.md' },
      { kind: 'doc', id: 'doc:2', root: 'repo:api', path: 'b.md' },
    ])
  })

  it('closes the tabs of documents removed, of a folder removed, and of a repo removed', () => {
    const opened = [
      { root: 'repo:api' as const, path: 'notes/a.md' },
      { root: 'repo:api' as const, path: 'b.md' },
      { root: 'repo:web' as const, path: 'c.md' },
    ].reduce((tabs, ref) => withDocOpened(tabs, 'p', ref), NO_TABS).tabsByScope.p
    expect(ids(tabsRemoved(opened, { kind: 'removed', root: 'repo:api', path: 'notes' }))).toEqual(['doc:1'])
    expect(ids(tabsRemoved(opened, { kind: 'removed', root: 'repo:api' }))).toEqual(['doc:1', 'doc:2'])
  })

  it('opens a terminal in a root, numbered with every other terminal', () => {
    expect(newTerminalTab(three, 'claude', 'repo:api:feature')).toEqual({
      kind: 'terminal',
      id: 'terminal:4',
      agent: 'claude',
      root: 'repo:api:feature',
    })
    expect(newTerminalTab(NO_TABS)).toEqual({ kind: 'terminal', id: 'terminal:1' })
  })

  it('closes a terminal with its whole root, and keeps it when only a path inside the root goes', () => {
    const open: Tab[] = [
      { kind: 'terminal', id: 'terminal:1', root: 'repo:api:feature' },
      { kind: 'terminal', id: 'terminal:2' },
      { kind: 'doc', id: 'doc:1', root: 'repo:api:feature', path: 'a.md' },
    ]
    expect(ids(tabsRemoved(open, { kind: 'removed', root: 'repo:api:feature' }))).toEqual(['terminal:1', 'doc:1'])
    expect(ids(tabsRemoved(open, { kind: 'removed', root: 'repo:api:feature', path: 'a.md' }))).toEqual(['doc:1'])
  })

  it("follows a renamed repo in a terminal's root and leaves one with no root alone", () => {
    const open = { ...NO_TABS, tabsByScope: { p: [newTerminalTab(NO_TABS, undefined, 'repo:api:feature'), terminal('terminal:2')] } }
    expect(withRepoTabsRenamed(open, 'p', { kind: 'repo-renamed', from: 'api', to: 'core' }).tabsByScope.p).toEqual([
      { kind: 'terminal', id: 'terminal:1', root: 'repo:core:feature' },
      terminal('terminal:2'),
    ])
  })

  it("keeps a stored terminal's root and drops a terminal whose root is not a name", () => {
    const rooted: Tab = { kind: 'terminal', id: 'terminal:1', root: 'repo:api:feature' }
    const stored = { tabsByScope: { p: [rooted, { kind: 'terminal', id: 'terminal:2', root: 3 }] }, activeByScope: {} }
    expect(parseStoredTabs(JSON.stringify(stored)).tabsByScope.p).toEqual([rooted])
  })

  it('closes the tabs of every worktree put to sleep at once', () => {
    const opened = [
      { root: 'repo:api:old' as const, path: 'a.md' },
      { root: 'repo:api:older' as const, path: 'b.md' },
      { root: 'repo:api' as const, path: 'c.md' },
    ].reduce((tabs, ref) => withDocOpened(tabs, 'p', ref), NO_TABS).tabsByScope.p
    expect(ids(tabsRemoved(opened, { kind: 'roots-removed', roots: ['repo:api:old', 'repo:api:older'] }))).toEqual(['doc:1', 'doc:2'])
  })

  it('drops tabs stored under a profile and project, from before projects belonged to no profile', () => {
    const doc: Tab = { kind: 'doc', id: 'doc:1', root: 'repo:api', path: 'a.md' }
    const stored = { tabsByScope: { p: [doc], 'you/p': [doc] }, activeByScope: { p: 'doc:1', 'you/p': 'doc:1' } }
    expect(parseStoredTabs(JSON.stringify(stored))).toEqual({
      ...NO_TABS,
      tabsByScope: { p: [doc] },
      activeByScope: { p: 'doc:1' },
      rootByScope: { p: 'repo:api' },
    })
  })

  it("chooses, for tabs saved before a checkout was chosen, the active tab's checkout, else the last one's that has one", () => {
    const rootless: Tab = { kind: 'terminal', id: 'terminal:9' }
    const doc: Tab = { kind: 'doc', id: 'doc:1', root: 'repo:api:feature', path: 'a.md' }
    const stored = { tabsByScope: { p: [rootless, doc] }, activeByScope: { p: 'terminal:9' } }
    expect(parseStoredTabs(JSON.stringify(stored)).rootByScope).toEqual({ p: 'repo:api:feature' })
    const closed = withTabsClosed(
      { ...parseStoredTabs(JSON.stringify(stored)), activeByScope: { p: 'doc:1' } },
      'p',
      ['doc:1'],
      ['project', 'repo:api', 'repo:api:feature'],
    )
    expect([closed.rootByScope.p, closed.activeByScope.p]).toEqual(['repo:api:feature', 'terminal:9'])
  })

  describe('scoped to a checkout', () => {
    const doc = (id: string, root: Tab['root']): Tab => ({ kind: 'doc', id, root: root!, path: 'a.md' })
    const shell = (id: string, root: Tab['root']): Tab => ({ kind: 'terminal', id, root })
    const rootless: Tab = { kind: 'terminal', id: 'terminal:9', agent: 'claude' }
    const opened = [
      shell('terminal:1', 'repo:api'),
      doc('doc:1', 'repo:api:feature'),
      shell('terminal:2', 'repo:api:feature'),
      rootless,
      doc('doc:2', 'project'),
    ].reduce((tabs, tab) => withTabOpened(tabs, 'p', tab), NO_TABS)

    it("shows a checkout's own tabs and those of no checkout, and the project's notes as a checkout of their own", () => {
      expect(ids(tabsShownIn(opened.tabsByScope.p!, 'repo:api:feature'))).toEqual(['doc:1', 'terminal:2', 'terminal:9'])
      expect(ids(tabsShownIn(opened.tabsByScope.p!, 'project'))).toEqual(['terminal:9', 'doc:2'])
    })

    it('chooses the checkout of the tab last opened or picked, but not for a terminal of no checkout', () => {
      expect(selectedRootOf(opened, 'p')).toBe('project')
      expect(selectedRootOf(withTabPicked(opened, 'p', 'terminal:9'), 'p')).toBe('project')
      expect(selectedRootOf(withTabPicked(opened, 'p', 'terminal:1'), 'p')).toBe('repo:api')
    })

    it('goes back to the tab last on show in a checkout, else its last tab, else none', () => {
      const pickedDoc = withTabPicked(opened, 'p', 'doc:1')
      const back = withRootSelected(withRootSelected(pickedDoc, 'p', 'repo:api'), 'p', 'repo:api:feature')
      expect(back.activeByScope.p).toBe('doc:1')
      expect(withRootSelected(opened, 'p', 'repo:api').activeByScope.p).toBe('terminal:1')
      const empty = withRootSelected(opened, 'p', 'repo:web')
      expect([selectedRootOf(empty, 'p'), empty.activeByScope.p]).toEqual(['repo:web', null])
    })

    it('hands the strip to the next tab of the same checkout when the one on show closes', () => {
      const onFeature = withTabPicked(opened, 'p', 'doc:1')
      expect(withTabsClosed(onFeature, 'p', ['doc:1']).activeByScope.p).toBe('terminal:2')
    })

    it('keeps the checkout chosen and the tab on show in each through a reload', () => {
      const chosen = withTabPicked(opened, 'p', 'terminal:1')
      expect(parseStoredTabs(JSON.stringify(chosen))).toEqual(chosen)
      const stray = { ...chosen, rootByScope: { p: 'nowhere' }, activeByRoot: { p: { nowhere: 'doc:1', 'repo:api': 7 } } }
      expect(parseStoredTabs(JSON.stringify(stray))).toMatchObject({ rootByScope: {}, activeByRoot: { p: {} } })
    })

    it('shows a terminal of no checkout, as one saved before terminals had one, whichever checkout is chosen', () => {
      const saved = withTabOpened(opened, 'p', terminal('terminal:5'))
      expect(ids(tabsShownIn(saved.tabsByScope.p!, 'repo:api:feature'))).toContain('terminal:5')
      expect(selectedRootOf(withTabPicked(withTabPicked(saved, 'p', 'doc:1'), 'p', 'terminal:5'), 'p')).toBe('repo:api:feature')
    })

    it('shows the tabs of a checkout the tree no longer has whichever checkout is chosen, and closes none', () => {
      const shown = tabsShownIn(opened.tabsByScope.p!, 'repo:api', ['project', 'repo:api'])
      expect(ids(shown)).toEqual(['terminal:1', 'doc:1', 'terminal:2', 'terminal:9'])
      expect(ids(tabsShownIn(opened.tabsByScope.p!, 'repo:api', []))).toEqual(['terminal:1', 'terminal:9'])
    })

    describe('once the checkout on show has gone', () => {
      const onFeature = withTabPicked(withTabPicked(opened, 'p', 'terminal:1'), 'p', 'doc:1')
      const known: DocRoot[] = ['project', 'repo:api']

      it("shows the repo's own checkout, else the project's first", () => {
        expect(rootOnShow(onFeature, 'p', known)).toBe('repo:api')
        expect(rootOnShow(onFeature, 'p', ['project', 'repo:web'])).toBe('repo:web')
        expect(rootOnShow(onFeature, 'p', [])).toBe('repo:api:feature')
      })

      it('hands the strip to that checkout and its tab, and keeps it chosen, when its tabs close', () => {
        const deleted = withTabsClosed(onFeature, 'p', ['doc:1', 'terminal:2'], known)
        expect([deleted.rootByScope.p, deleted.activeByScope.p]).toEqual(['repo:api', 'terminal:1'])
        expect(deleted.activeByRoot.p).toEqual({ 'repo:api': 'terminal:1', project: 'doc:2' })
      })

      it('does the same when only the stray tab on show closes', () => {
        const closed = withTabsClosed(onFeature, 'p', ['doc:1'], known)
        expect([closed.rootByScope.p, closed.activeByScope.p]).toEqual(['repo:api', 'terminal:1'])
      })

      it('puts a tab beside it on show for tabs saved before a checkout was chosen', () => {
        const saved = withTabsClosed({ ...onFeature, rootByScope: {}, activeByRoot: {} }, 'p', ['doc:1', 'terminal:2'], known)
        expect([saved.rootByScope.p, saved.activeByScope.p]).toEqual(['repo:api', 'terminal:9'])
      })

      it("shows a stray tab picked in its repo's own checkout, and in its own strip once its checkout is back", () => {
        const picked = withTabPicked(opened, 'p', 'doc:1')
        expect(rootOnShow(picked, 'p', known)).toBe('repo:api')
        expect(ids(tabsShownIn(picked.tabsByScope.p!, rootOnShow(picked, 'p', known), known))).toContain('doc:1')
        const back: DocRoot[] = [...known, 'repo:api:feature']
        expect(rootOnShow(picked, 'p', back)).toBe('repo:api:feature')
        expect(ids(tabsShownIn(picked.tabsByScope.p!, rootOnShow(picked, 'p', back), back))).toContain('doc:1')
      })

      it('hands the strip to a tab of the checkout on show before a stray one from another repo', () => {
        const tabs = [doc('doc:1', 'repo:api'), doc('doc:2', 'repo:web:old'), doc('doc:3', 'repo:api')].reduce(
          (current, tab) => withTabOpened(current, 'p', tab),
          NO_TABS,
        )
        const closed = withTabsClosed(withTabPicked(tabs, 'p', 'doc:1'), 'p', ['doc:1'], ['project', 'repo:api', 'repo:web'])
        expect([closed.rootByScope.p, closed.activeByScope.p]).toEqual(['repo:api', 'doc:3'])
      })

      it("keeps a stray tab's checkout chosen while another tab closes, so it is on show once the checkout is back", () => {
        const closed = withTabsClosed(withTabPicked(opened, 'p', 'doc:1'), 'p', ['terminal:1'], known)
        expect([closed.rootByScope.p, closed.activeByScope.p]).toEqual(['repo:api:feature', 'doc:1'])
        const back: DocRoot[] = [...known, 'repo:api:feature']
        expect(ids(tabsShownIn(closed.tabsByScope.p!, rootOnShow(closed, 'p', back), back))).toContain('doc:1')
      })
    })

    it('renames the tab remembered in each checkout with its repo', () => {
      const picked = withTabPicked(opened, 'p', 'doc:1')
      const renamed = withRepoTabsRenamed(picked, 'p', { kind: 'repo-renamed', from: 'api', to: 'svc' })
      expect(withRootSelected(withRootSelected(renamed, 'p', 'project'), 'p', 'repo:svc:feature').activeByScope.p).toBe('doc:1')
    })
  })

  it('puts a terminal in the checkout chosen, else the project’s first, and nowhere in a project with no repository', () => {
    const roots = [
      { root: 'project' as const, entries: [] },
      { root: 'repo:api' as const, entries: [], branch: 'main' },
      { root: 'repo:api:feature' as const, entries: [], branch: 'feature' },
    ]
    expect(terminalRootOf(roots, 'repo:api:feature')).toBe('repo:api:feature')
    expect(terminalRootOf(roots, 'project')).toBe('repo:api')
    expect(terminalRootOf(roots.slice(0, 1), 'project')).toBeUndefined()
  })

  describe('of an extension', () => {
    const wordCount: Omit<ExtensionTab, 'id'> = {
      kind: 'extension',
      source: 'user',
      extension: 'word-count',
      view: 'main',
      title: 'Word count',
      icon: 'file',
    }
    const onFeature: Omit<ExtensionTab, 'id'> = { ...wordCount, view: 'branch', title: 'Branch', root: 'repo:api:feature' }

    it('reads a stored extension tab back, and drops one missing a field or of no root it knows', () => {
      const kept: Tab[] = [
        { ...wordCount, id: 'extension:1' },
        { ...onFeature, id: 'extension:2' },
      ]
      const { title: _title, ...untitled } = { ...wordCount, id: 'extension:3' }
      const stored = {
        tabsByScope: {
          p: [...kept, untitled, { ...wordCount, id: 'extension:4', source: 'elsewhere' }, { ...onFeature, id: 'extension:5', root: 'nowhere' }],
        },
        activeByScope: {},
      }
      expect(parseStoredTabs(JSON.stringify(stored)).tabsByScope.p).toEqual(kept)
    })

    it('goes back to a view open already, and opens another of the same extension beside it', () => {
      const once = withExtensionOpened(NO_TABS, 'p', wordCount)
      const twice = withExtensionOpened(withExtensionOpened(once, 'p', onFeature), 'p', wordCount)
      expect(ids(twice.tabsByScope.p)).toEqual(['extension:1', 'extension:2'])
      expect(twice.activeByScope.p).toBe('extension:1')
      expect(ids(withExtensionOpened(twice, 'p', { ...wordCount, source: 'project' }).tabsByScope.p)).toEqual([
        'extension:1',
        'extension:2',
        'extension:3',
      ])
    })

    it('shows a view of the project in every checkout, and a view of a checkout in its own', () => {
      const open = withExtensionOpened(withExtensionOpened(NO_TABS, 'p', wordCount), 'p', onFeature).tabsByScope.p!
      expect(ids(tabsShownIn(open, 'repo:api:feature'))).toEqual(['extension:1', 'extension:2'])
      expect(ids(tabsShownIn(open, 'repo:api'))).toEqual(['extension:1'])
      expect(ids(tabsShownIn(open, 'project'))).toEqual(['extension:1'])
    })
  })
})

describe('split terminals', () => {
  const agentTab: Tab = { kind: 'terminal', id: 'terminal:1', agent: 'claude', root: 'repo:api' }
  const split = withTerminalSplit(withTabOpened(NO_TABS, 'p', agentTab), 'p', 'terminal:1', 'terminal:1', 'right')

  it('opens a pane under a name no shell has, counting the panes of every tab', () => {
    expect(split.tabsByScope.p).toEqual([{ ...agentTab, layout: { direction: 'right', ratio: 0.5, first: 'terminal:1', second: 'terminal:2' } }])
    expect(nextTerminalId(split)).toBe('terminal:3')
  })

  it('keeps the tab and its id when the first pane goes, without its agent, and closes it with the last', () => {
    const left = withTerminalPaneClosed(split, 'p', 'terminal:1', 'terminal:1')
    expect(left.tabsByScope.p).toEqual([{ kind: 'terminal', id: 'terminal:1', root: 'repo:api', layout: 'terminal:2' }])
    expect(nextTerminalId(left)).toBe('terminal:3')
    const closed = withTerminalPaneClosed(left, 'p', 'terminal:1', 'terminal:2')
    expect(closed.tabsByScope.p).toEqual([])
    expect(closed.activeByScope.p).toBeNull()
  })

  it('keeps the agent when another pane goes', () => {
    expect(withTerminalPaneClosed(split, 'p', 'terminal:1', 'terminal:2').tabsByScope.p).toEqual([{ ...agentTab, layout: 'terminal:1' }])
  })

  it('comes back from storage as it was, and drops a tab whose layout is broken', () => {
    const resized = withTerminalSplitResized(split, 'p', 'terminal:1', '', 0.3)
    expect(parseStoredTabs(JSON.stringify(resized))).toEqual(resized)
    const broken = { ...split, tabsByScope: { p: [{ ...agentTab, layout: { direction: 'up' } }] } }
    expect(parseStoredTabs(JSON.stringify(broken)).tabsByScope.p).toEqual([])
  })
})

describe('moving a tab', () => {
  it('puts it before or after another and leaves the tab on show', () => {
    const last = withTabMoved(three, 'p', 'terminal:1', 'terminal:3', 'after')
    expect(ids(last.tabsByScope.p)).toEqual(['terminal:2', 'terminal:3', 'terminal:1'])
    expect(last.activeByScope.p).toBe('terminal:3')
    expect(ids(withTabMoved(three, 'p', 'terminal:3', 'terminal:1', 'before').tabsByScope.p)).toEqual(['terminal:3', 'terminal:1', 'terminal:2'])
  })

  it('lands beside the tab named when another checkout’s tabs stand between', () => {
    const inRoot = (id: string, root: DocRoot): Tab => ({ kind: 'terminal', id, root })
    const open = [inRoot('terminal:1', 'repo:a'), inRoot('terminal:2', 'repo:b'), inRoot('terminal:3', 'repo:a')]
    const mixed = open.reduce((tabs, tab) => withTabOpened(tabs, 'p', tab), NO_TABS)
    const moved = withTabMoved(mixed, 'p', 'terminal:3', 'terminal:1', 'before')
    expect(ids(tabsShownIn(moved.tabsByScope.p!, 'repo:a', ['repo:a', 'repo:b']))).toEqual(['terminal:3', 'terminal:1'])
    expect(ids(tabsShownIn(moved.tabsByScope.p!, 'repo:b', ['repo:a', 'repo:b']))).toEqual(['terminal:2'])
  })

  it('changes nothing for a move onto itself or beside a tab that has closed', () => {
    expect(withTabMoved(three, 'p', 'terminal:1', 'terminal:1', 'after')).toBe(three)
    expect(withTabMoved(three, 'p', 'terminal:1', 'terminal:9', 'after')).toBe(three)
  })
})
