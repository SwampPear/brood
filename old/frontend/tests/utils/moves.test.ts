import { describe, expect, it } from 'vitest'
import { movedPathOf } from '@/utils/explorer/Moves'

describe('movedPathOf', () => {
  it('keeps the name and changes the folder', () => {
    expect(movedPathOf('notes/plan.md', 'archive/2026')).toBe('archive/2026/plan.md')
    expect(movedPathOf('notes/plan.md', '')).toBe('plan.md')
    expect(movedPathOf('plan.md', 'notes')).toBe('notes/plan.md')
  })

  it('is null for a drop on the folder the file is in', () => {
    expect(movedPathOf('notes/plan.md', 'notes')).toBeNull()
    expect(movedPathOf('plan.md', '')).toBeNull()
  })
})
