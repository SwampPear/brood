import { renderToStaticMarkup } from 'react-dom/server'
import { describe, expect, it } from 'vitest'
import { TextArea } from '@/components/core/form/TextArea'

const render = (footer?: string) =>
  renderToStaticMarkup(<TextArea label="Instructions" value="Sort the tickets." onChange={() => {}} placeholder="What to do" footer={footer} />)

describe('TextArea', () => {
  it('names its textarea with its label', () => {
    const markup = render()
    const id = markup.match(/<label for="([^"]+)">Instructions<\/label>/)?.[1]
    expect(id).toBeDefined()
    expect(markup).toMatch(new RegExp(`<textarea id="${id}"`))
    expect(markup).toContain('Sort the tickets.</textarea>')
  })

  it('shows its footer under the text', () => {
    expect(render('Agent picker')).toMatch(/<\/textarea><div[^>]*>Agent picker<\/div>/)
    expect(render()).not.toContain('Agent picker')
  })
})
