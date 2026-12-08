import { describe, expect, it } from 'vitest'
import { revealed, scan } from '@/components/editor/preview/Scan'

const classes = (text: string) => scan(text).styled.map((style) => style.className)

describe('scan', () => {
  it('styles headings by level and hides their hashes', () => {
    const found = scan('## Title')
    expect(found.styled).toContainEqual({ from: 0, to: 8, className: 'md-h2' })
    expect(found.markers[0]).toMatchObject({ from: 0, to: 3 })
  })

  it('finds emphasis, code and links', () => {
    expect(classes('**bold** `code` [a](b)')).toEqual(expect.arrayContaining(['md-strong', 'md-code', 'md-link']))
  })

  it('reads nothing inside a code fence', () => {
    expect(classes('```\n# not a heading\n```')).not.toContain('md-h1')
  })

  it('finds tasks and whether they are done', () => {
    expect(scan('- [x] done\n- [ ] open').tasks.map((task) => task.done)).toEqual([true, false])
  })

  it('reveals a marker when a cursor touches what it belongs to', () => {
    expect(revealed({ from: 0, to: 8 }, [{ from: 8, to: 8 }])).toBe(true)
    expect(revealed({ from: 0, to: 8 }, [{ from: 9, to: 9 }])).toBe(false)
  })
})
