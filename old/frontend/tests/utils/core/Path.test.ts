import { describe, expect, it } from 'vitest'
import { ancestorsOf, isImagePath, isInsideFolder, joinPath, parentOf, rebasePath, resolveFrom } from '@/utils/core/Path'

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

describe('links in a document', () => {
  it('resolves a relative link against the document folder', () => {
    expect(resolveFrom('docs/architecture.ipynb', 'images/data-flow.png')).toBe('docs/images/data-flow.png')
    expect(resolveFrom('docs/deep/a.ipynb', '../b%20c.png?raw=1')).toBe('docs/b c.png')
    expect(resolveFrom('a.ipynb', './x.svg')).toBe('x.svg')
    expect(resolveFrom('a.ipynb', 'a%23b.png')).toBe('a#b.png')
  })

  it('leaves URLs, absolute paths and links out of the root alone', () => {
    for (const link of [
      'https://x.y/a.png',
      'data:image/png;base64,AA',
      'attachment:a.png',
      '/abs.png',
      '#top',
      '../out.png',
      'a%zz.png',
      '100%.png',
    ]) {
      expect(resolveFrom('a.ipynb', link)).toBeNull()
    }
  })

  it('knows which paths are images', () => {
    expect(isImagePath('a/b.PNG')).toBe(true)
    expect(isImagePath('a/b.ipynb')).toBe(false)
  })
})
