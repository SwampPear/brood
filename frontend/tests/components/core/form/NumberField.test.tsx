import { renderToStaticMarkup } from 'react-dom/server'
import { describe, expect, it } from 'vitest'
import { NumberField } from '@/components/core/form/NumberField'

const render = (value: string) => renderToStaticMarkup(<NumberField label="Days" value={value} onChange={() => {}} min={0} max={3} />)

describe('NumberField', () => {
  it('names its input and its step buttons for what they change', () => {
    const markup = render('2')
    expect(markup).toMatch(/<input[^>]*type="number"[^>]*aria-label="Days"/)
    expect(markup).toContain('aria-label="Decrease Days"')
    expect(markup).toContain('aria-label="Increase Days"')
  })

  it('disables the step that would leave its range', () => {
    expect(render('0')).toMatch(/aria-label="Decrease Days" disabled=""/)
    expect(render('3')).toMatch(/aria-label="Increase Days" disabled=""/)
    expect(render('1')).not.toContain('disabled=""')
  })
})
