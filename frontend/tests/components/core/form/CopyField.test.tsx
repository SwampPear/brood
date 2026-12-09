import { renderToStaticMarkup } from 'react-dom/server'
import { describe, expect, it } from 'vitest'
import { CopyField } from '@/components/core/form/CopyField'

describe('CopyField', () => {
  it('shows its value read-only beside a button named for what it copies', () => {
    const markup = renderToStaticMarkup(<CopyField label="Passphrase" value="abcd-ef01" />)
    expect(markup).toMatch(/<input[^>]*readOnly=""[^>]*value="abcd-ef01"/)
    expect(markup).toContain('aria-label="Copy Passphrase"')
  })
})
