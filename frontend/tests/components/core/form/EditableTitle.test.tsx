import { renderToStaticMarkup } from 'react-dom/server'
import { describe, expect, it } from 'vitest'
import { EditableTitle } from '@/components/core/form/EditableTitle'

describe('EditableTitle', () => {
  it('is a heading that is its own field, with a pencil to its right shown on hover', () => {
    const markup = renderToStaticMarkup(<EditableTitle value="triage" label="Automation" onRename={async () => null} />)
    expect(markup).toMatch(
      /<h1[^>]*><input[^>]*aria-label="Automation name"[^>]*value="triage"[^>]*\/><button[^>]*opacity-0 group-hover:opacity-100[^>]*aria-label="Rename Automation"/,
    )
  })
})
