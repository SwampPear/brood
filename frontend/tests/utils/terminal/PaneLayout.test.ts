import { describe, expect, it } from 'vitest'
import { isPaneLayout, placed, sessionsOf, withoutPane, withPaneSplit, withSplitRatio } from '@/utils/terminal/PaneLayout'

const right = withPaneSplit('a', 'a', 'right', 'b')
const nested = withPaneSplit(right, 'b', 'down', 'c')

describe('pane layout', () => {
  it('splits only the pane named, and reads the panes in order', () => {
    expect(nested).toEqual({
      direction: 'right',
      ratio: 0.5,
      first: 'a',
      second: { direction: 'down', ratio: 0.5, first: 'b', second: 'c' },
    })
    expect(sessionsOf(nested)).toEqual(['a', 'b', 'c'])
  })

  it('gives a closed pane’s space to the one beside it', () => {
    expect(withoutPane(nested, 'b')).toEqual({ direction: 'right', ratio: 0.5, first: 'a', second: 'c' })
    expect(withoutPane(nested, 'a')).toEqual({ direction: 'down', ratio: 0.5, first: 'b', second: 'c' })
    expect(withoutPane('a', 'a')).toBeNull()
    expect(withoutPane(nested, 'gone')).toEqual(nested)
  })

  it('places every pane and split, by the ratio of each split on the way', () => {
    const { panes, splits } = placed(withSplitRatio(nested, '2', 0.25))
    expect(panes).toEqual([
      { session: 'a', rect: { left: 0, top: 0, width: 0.5, height: 1 } },
      { session: 'b', rect: { left: 0.5, top: 0, width: 0.5, height: 0.25 } },
      { session: 'c', rect: { left: 0.5, top: 0.25, width: 0.5, height: 0.75 } },
    ])
    expect(splits.map(({ path, direction }) => [path, direction])).toEqual([
      ['', 'right'],
      ['2', 'down'],
    ])
  })

  it('knows a layout from anything else', () => {
    expect(isPaneLayout(nested)).toBe(true)
    expect(isPaneLayout({ direction: 'right', ratio: 1, first: 'a', second: 'b' })).toBe(false)
    expect(isPaneLayout({ direction: 'right', ratio: 0.5, first: 'a' })).toBe(false)
    expect(isPaneLayout(null)).toBe(false)
  })
})
