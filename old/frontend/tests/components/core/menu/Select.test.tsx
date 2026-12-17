import { renderToStaticMarkup } from 'react-dom/server'
import { describe, expect, it } from 'vitest'
import { Select } from '@/components/core/menu/Select'

const OPTIONS = [
  { value: 'ink', label: 'Ink' },
  { value: 'sand', label: 'Sand' },
]

describe('Select', () => {
  it('shows the chosen option on its trigger', () => {
    const markup = renderToStaticMarkup(<Select label="Theme" value="sand" options={OPTIONS} onChange={() => {}} />)
    expect(markup).toContain('aria-label="Theme"')
    expect(markup).toContain('>Sand<')
    expect(markup).not.toContain('>Ink<')
  })
})
