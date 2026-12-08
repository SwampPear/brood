import { describe, expect, it } from 'vitest'
import { triggerAt } from '@/components/editor/Commands'

describe('commands', () => {
  it('opens on a slash at the start of a line, filtered by what follows it', () => {
    const text = 'intro\n/tab'
    const found = triggerAt(text, text.length)
    expect(found?.items.map((command) => command.title)).toEqual(['Table'])
    expect(found?.from).toBe(6)
  })

  it('stays shut for a slash inside a sentence or one nothing matches', () => {
    expect(triggerAt('a/b', 3)).toBeNull()
    expect(triggerAt('/zzz', 4)).toBeNull()
  })
})
