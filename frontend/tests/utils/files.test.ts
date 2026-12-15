import { describe, expect, it } from 'vitest'
import { displayName, iconFor, isImagePath } from '@/utils/file/Files'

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

  it('titles a note by its basename and leaves every other file named in full', () => {
    expect(displayName('plan.md')).toBe('plan')
    expect(displayName('main.rs')).toBe('main.rs')
    expect(displayName('.env')).toBe('.env')
  })

  it('knows the image types', () => {
    expect(isImagePath('x/y.svg')).toBe(true)
    expect(isImagePath('x/y.md')).toBe(false)
  })
})
