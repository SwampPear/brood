import { describe, expect, it } from 'vitest'
import { displayName, fileTag, iconFor, isImagePath } from '@/utils/file/Files'

describe('Files', () => {
  it('picks an icon by extension', () => {
    expect(iconFor('a.md')).toBe('file-text')
    expect(iconFor('a.pdf')).toBe('file-text')
    expect(iconFor('a.PNG')).toBe('image')
    expect(iconFor('a.ipynb')).toBe('notebook')
    expect(iconFor('a.chart')).toBe('workflow')
    expect(iconFor('a.rs')).toBe('file')
    expect(iconFor('Makefile')).toBe('file')
  })

  it('titles a note by its basename and tags every other file by its extension', () => {
    expect(displayName('plan.md')).toBe('plan')
    expect(displayName('main.rs')).toBe('main.rs')
    expect(fileTag('plan.md')).toBeNull()
    expect(fileTag('main.rs')).toBe('rs')
    expect(fileTag('Makefile')).toBeNull()
    expect(fileTag('.env')).toBeNull()
  })

  it('knows the image types', () => {
    expect(isImagePath('x/y.svg')).toBe(true)
    expect(isImagePath('x/y.md')).toBe(false)
  })
})
