import { describe, expect, it } from 'vitest'
import { continueList, indent, INDENT, outdent } from '@/components/editor/lists/Lists'

describe('lists', () => {
  it('continues a bullet on Enter', () => {
    expect(continueList(['- milk'], [{ line: 0, column: 6 }])?.[0].text).toContain('- ')
  })

  it('counts a numbered list on', () => {
    expect(continueList(['1. milk'], [{ line: 0, column: 7 }])?.[0].text).toContain('2. ')
  })

  it('carries an empty box onto the next task', () => {
    expect(continueList(['- [x] milk'], [{ line: 0, column: 10 }])?.[0].text).toContain('- [ ] ')
  })

  it('leaves Enter alone outside a list', () => {
    expect(continueList(['milk'], [{ line: 0, column: 4 }])).toBeNull()
  })

  it('indents a list item one level and outdents it back', () => {
    const lines = ['- milk']
    const region = { start: { line: 0, column: 2 }, end: { line: 0, column: 2 } }
    const [deeper] = indent(lines, [region])
    expect(deeper.text).toBe(INDENT)
    const [back] = outdent([`${INDENT}- milk`], [region])
    expect(back.text).toBe('')
  })
})
