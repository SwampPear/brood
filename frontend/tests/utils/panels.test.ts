import { describe, expect, it } from 'vitest'
import type { Panels } from '@/types/Panel'
import { parseStoredPanels, withKindPicked, withPanelMoved, withPanelShellGone, withPanelToggled } from '@/utils/terminal/Panels'

const P = '/p'

function numbered() {
  let count = 0
  return () => `s${++count}`
}

const opened = (newSession = numbered()) => withPanelToggled({}, P, 'repo:site', newSession)

describe('a bottom terminal', () => {
  it('starts with a plain shell, which hiding and showing keeps', () => {
    const open = opened()
    expect(open[P]).toEqual({ open: true, root: 'repo:site', kind: 'shell', sessions: { shell: 's1' } })
    const hidden = withPanelToggled(open, P, 'project', numbered())
    expect(hidden[P]).toEqual({ ...open[P], open: false })
    expect(withPanelToggled(hidden, P, 'project', numbered())).toEqual(open)
  })

  it('starts an agent once, the first time it is picked', () => {
    const newSession = numbered()
    const picked = withKindPicked(opened(newSession), P, 'codex', newSession)
    expect(picked[P]).toMatchObject({ kind: 'codex', sessions: { shell: 's1', codex: 's2' } })
    const back = withKindPicked(withKindPicked(picked, P, 'shell', newSession), P, 'codex', newSession)
    expect(back).toEqual(picked)
  })

  it('shows what is left when a shell exits, and goes with the last', () => {
    const newSession = numbered()
    const both = withKindPicked(opened(newSession), P, 'codex', newSession)
    const left = withPanelShellGone(both, P, 's2')
    expect(left[P]).toMatchObject({ kind: 'shell', sessions: { shell: 's1' } })
    expect(withPanelShellGone(left, P, 's1')).toEqual({})
  })

  it('follows a renamed project, and goes with a deleted one', () => {
    const open = opened()
    expect(withPanelMoved(open, P, '/q')).toEqual({ '/q': open[P] })
    expect(withPanelMoved(open, P, null)).toEqual({})
    expect(withPanelMoved(open, '/none', '/q')).toEqual(open)
  })

  it('comes back from storage, less what no longer reads as one', () => {
    const open = opened()
    const broken = { ...open, '/gone': { ...open[P], kind: 'codex' }, '/odd': 3 } as unknown as Panels
    expect(parseStoredPanels(JSON.stringify(broken))).toEqual(open)
    expect(parseStoredPanels('nonsense')).toEqual({})
  })
})
