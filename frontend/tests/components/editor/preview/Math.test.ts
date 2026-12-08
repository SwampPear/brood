import { describe, expect, it } from 'vitest'
import { findMath } from '@/components/editor/preview/Math'

describe('math', () => {
  it('finds display and inline equations', () => {
    expect(findMath('$$x^2$$ and $y$')).toEqual([
      { from: 0, to: 7, latex: 'x^2', block: true },
      { from: 12, to: 15, latex: 'y', block: false },
    ])
  })

  it('does not read prices as equations', () => {
    expect(findMath('from $289k to $1.25M')).toEqual([])
  })
})
