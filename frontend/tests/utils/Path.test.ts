import { describe, expect, it } from 'vitest'
import { ancestorsOf, isInsideFolder, joinPath, parentOf, rebasePath } from '@/utils/Path'

describe('paths', () => {
  it('joins onto the root without a leading slash', () => {
    expect(joinPath('', 'a.md')).toBe('a.md')
    expect(joinPath('notes', 'a.md')).toBe('notes/a.md')
  })

  it('reads parents and ancestors', () => {
    expect(parentOf('a.md')).toBe('')
    expect(parentOf('notes/deep/a.md')).toBe('notes/deep')
    expect(ancestorsOf('notes/deep/a.md')).toEqual(['notes', 'notes/deep'])
  })

  it('does not take a sibling sharing a prefix for something inside', () => {
    expect(isInsideFolder('notes/a.md', 'notes')).toBe(true)
    expect(isInsideFolder('notes-old/a.md', 'notes')).toBe(false)
  })

  it('carries a path along when it or a folder holding it moves', () => {
    expect(rebasePath('notes/a.md', 'notes/a.md', 'archive/a.md')).toBe('archive/a.md')
    expect(rebasePath('notes/deep/a.md', 'notes', 'archive/notes')).toBe('archive/notes/deep/a.md')
    expect(rebasePath('notes-old/a.md', 'notes', 'archive')).toBe('notes-old/a.md')
  })
})
