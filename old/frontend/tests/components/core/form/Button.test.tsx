import { renderToStaticMarkup } from 'react-dom/server'
import { describe, expect, it } from 'vitest'
import { Button } from '@/components/core/form/Button'

describe('Button', () => {
  it('is a plain button unless it submits', () => {
    expect(renderToStaticMarkup(<Button>Save</Button>)).toContain('type="button"')
    expect(renderToStaticMarkup(<Button submit>Save</Button>)).toContain('type="submit"')
    expect(renderToStaticMarkup(<Button form="profile">Save</Button>)).toContain('type="submit"')
  })

  it('draws three sweep plates behind its label', () => {
    expect(renderToStaticMarkup(<Button>Save</Button>).match(/<i /g)).toHaveLength(3)
  })
})
