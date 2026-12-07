import { renderToStaticMarkup } from 'react-dom/server'
import { describe, expect, it } from 'vitest'
import { Icon } from '@/components/core/Icon'

describe('Icon', () => {
  it('draws a glyph at the size asked', () => {
    const markup = renderToStaticMarkup(<Icon name="check" size={24} />)
    expect(markup).toContain('width="24"')
    expect(markup).toContain('d="M5 12.5l4.5 4.5L19 7"')
  })

  it('rotates a shared glyph into its direction', () => {
    expect(renderToStaticMarkup(<Icon name="arrow-right" />)).toContain('transform="rotate(180 12 12)"')
  })

  it('exposes both shapes of a morphing glyph', () => {
    const markup = renderToStaticMarkup(<Icon name="caret-down" />)
    expect(markup).toContain('--icon-d-rest')
    expect(markup).toContain('--icon-d-active')
  })
})
