import { renderToStaticMarkup } from 'react-dom/server'
import { describe, expect, it } from 'vitest'
import { Icon, isIconName } from '@/components/core/icon/Icon'

describe('Icon', () => {
  it('draws a glyph at the size asked', () => {
    const markup = renderToStaticMarkup(<Icon name="check" size={24} />)
    expect(markup).toContain('width="24"')
    expect(markup).toContain('d="M5 12.5l4.5 4.5L19 7"')
  })

  it('exposes both shapes of a morphing glyph', () => {
    const markup = renderToStaticMarkup(<Icon name="caret-down" />)
    expect(markup).toContain('--icon-d-rest')
    expect(markup).toContain('--icon-d-active')
  })

  it('knows its own names and no others', () => {
    expect(isIconName('file')).toBe(true)
    expect(isIconName('toString')).toBe(false)
    expect(isIconName('nope')).toBe(false)
  })
})
