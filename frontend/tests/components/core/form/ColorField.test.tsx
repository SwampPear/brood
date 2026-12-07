import { renderToStaticMarkup } from 'react-dom/server'
import { describe, expect, it } from 'vitest'
import { ColorField } from '@/components/core/form/ColorField'

describe('ColorField', () => {
  it('checks the swatch that matches the value, whatever its case', () => {
    const markup = renderToStaticMarkup(<ColorField label="Color" value="#C084FC" colors={['#c084fc', '#22d3ee']} onChange={() => {}} />)
    expect(markup).toContain('role="radiogroup" aria-label="Color"')
    expect(markup).toMatch(/aria-checked="true" aria-label="#c084fc"/)
    expect(markup).toMatch(/aria-checked="false" aria-label="#22d3ee"/)
  })
})
