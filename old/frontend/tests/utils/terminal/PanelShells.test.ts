import { describe, expect, it } from 'vitest'
import {
  newPanelShell,
  panelSessionsOf,
  panelShellOf,
  parseStoredPanelShells,
  withCheckout,
  withCheckoutsRenamed,
  withoutCheckouts,
} from '@/utils/terminal/PanelShells'

describe('panel shells', () => {
  it('names each panel shell apart', () => {
    expect(newPanelShell()).toMatch(/^panel:/)
    expect(newPanelShell()).not.toBe(newPanelShell())
  })

  it('reads back only names it can use', () => {
    expect(parseStoredPanelShells(null)).toEqual({})
    expect(parseStoredPanelShells('{not json')).toEqual({})
    expect(parseStoredPanelShells('[]')).toEqual({})
    expect(
      parseStoredPanelShells(JSON.stringify({ p: { 'repo:api': 'panel:1', 'repo:api:feature': 'panel:2', nowhere: 'panel:3', project: 4 }, q: 2 })),
    ).toEqual({
      p: { 'repo:api': 'panel:1', 'repo:api:feature': 'panel:2' },
    })
    expect(parseStoredPanelShells(JSON.stringify({ p: { project: 'panel:1' }, 'you/p': { project: 'panel:2' } }))).toEqual({
      p: { project: 'panel:1' },
    })
  })

  it('files a panel saved before panels had a checkout under the project itself', () => {
    expect(parseStoredPanelShells(JSON.stringify({ p: 'panel:1', q: 2 }))).toEqual({ p: { project: 'panel:1' } })
  })

  it('keeps a panel for each checkout of each project', () => {
    const panels = withCheckout(withCheckout({}, 'p', 'repo:api', 'panel:1'), 'p', 'repo:api:feature', 'panel:2')
    expect(panels).toEqual({ p: { 'repo:api': 'panel:1', 'repo:api:feature': 'panel:2' } })
    expect(withoutCheckouts(panels, 'p', ['repo:api:feature'])).toEqual({ p: { 'repo:api': 'panel:1' } })
    expect(withoutCheckouts(panels, 'q', ['repo:api'])).toBe(panels)
  })

  it('follows a repo to its new name, each worktree with it', () => {
    const panels = { p: { 'repo:api': 'panel:1', 'repo:api:feature': 'panel:2', 'repo:web': 'panel:3' } } as const
    expect(withCheckoutsRenamed(panels, 'p', 'api', 'service')).toEqual({
      p: { 'repo:service': 'panel:1', 'repo:service:feature': 'panel:2', 'repo:web': 'panel:3' },
    })
  })

  it('lists every shell a project’s panels could run by checkout, the project’s own left out', () => {
    const panels = { p: { 'repo:api:feature': 'panel:1', project: 'panel:2' }, q: { 'repo:api': 'panel:3' } } as const
    expect(panelSessionsOf(panels, 'p', ['shell', 'claude'])).toEqual([
      { root: 'repo:api:feature', session: 'panel:1' },
      { root: 'repo:api:feature', session: 'panel:1:claude' },
    ])
  })

  it('keeps the panel name for its plain shell and names each agent after it', () => {
    expect(panelShellOf('panel:1', 'shell')).toBe('panel:1')
    expect(panelShellOf('panel:1', 'claude')).toBe('panel:1:claude')
  })
})
