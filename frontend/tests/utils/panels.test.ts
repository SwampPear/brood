import { describe, expect, it } from 'vitest'
import type { Panels } from '@/types/Panel'
import {
  parseStoredPanels,
  withCheckoutPanelDropped,
  withKindPicked,
  withPanelMoved,
  withPanelShellGone,
  withPanelToggled,
} from '@/utils/terminal/Panels'

const P = '/p'
const SITE = 'repo:site'
const FEATURE = 'repo:site:feature'

function numbered() {
  let count = 0
  return () => `s${++count}`
}

const opened = (newSession = numbered()) => withPanelToggled({}, P, SITE, newSession)

describe('a bottom terminal', () => {
  it('starts with a plain shell, which hiding and showing keeps', () => {
    const open = opened()
    expect(open[P][SITE]).toEqual({ open: true, root: SITE, kind: 'shell', sessions: { shell: 's1' } })
    const hidden = withPanelToggled(open, P, SITE, numbered())
    expect(hidden[P][SITE]).toEqual({ ...open[P][SITE], open: false })
    expect(withPanelToggled(hidden, P, SITE, numbered())).toEqual(open)
  })

  it('starts an agent once, the first time it is picked', () => {
    const newSession = numbered()
    const picked = withKindPicked(opened(newSession), P, SITE, 'codex', newSession)
    expect(picked[P][SITE]).toMatchObject({ kind: 'codex', sessions: { shell: 's1', codex: 's2' } })
    const back = withKindPicked(withKindPicked(picked, P, SITE, 'shell', newSession), P, SITE, 'codex', newSession)
    expect(back).toEqual(picked)
  })

  it('shows what is left when a shell exits, and goes with the last', () => {
    const newSession = numbered()
    const both = withKindPicked(opened(newSession), P, SITE, 'codex', newSession)
    const left = withPanelShellGone(both, P, SITE, 's2')
    expect(left[P][SITE]).toMatchObject({ kind: 'shell', sessions: { shell: 's1' } })
    expect(withPanelShellGone(left, P, SITE, 's1')).toEqual({})
  })

  it('follows a renamed project, and goes with a deleted one', () => {
    const open = opened()
    expect(withPanelMoved(open, P, '/q')).toEqual({ '/q': open[P] })
    expect(withPanelMoved(open, P, null)).toEqual({})
    expect(withPanelMoved(open, '/none', '/q')).toEqual(open)
  })

  it('comes back from storage, less what no longer reads as one', () => {
    const open = opened()
    const broken = { ...open, '/gone': { [SITE]: { ...open[P][SITE], kind: 'codex' } }, '/odd': 3 } as unknown as Panels
    expect(parseStoredPanels(JSON.stringify(broken))).toEqual(open)
    expect(parseStoredPanels('nonsense')).toEqual({})
  })
  it('is each checkout’s own, and goes with a deleted one', () => {
    const newSession = numbered()
    const both = withPanelToggled(opened(newSession), P, FEATURE, newSession)
    expect(both[P]).toMatchObject({ [SITE]: { sessions: { shell: 's1' } }, [FEATURE]: { sessions: { shell: 's2' } } })
    expect(withCheckoutPanelDropped(both, P, FEATURE)).toEqual(opened())
    expect(withCheckoutPanelDropped(opened(), P, SITE)).toEqual({})
  })

  it('saved when a project had one comes back as its checkout’s', () => {
    const open = opened()
    expect(parseStoredPanels(JSON.stringify({ [P]: open[P][SITE] }))).toEqual(open)
  })
})
