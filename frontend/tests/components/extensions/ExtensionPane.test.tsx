import { renderToStaticMarkup } from 'react-dom/server'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { ExtensionPane } from '@/components/extensions/ExtensionPane'
import type { Extension } from '@/types/Extension'
import type { ExtensionTab } from '@/types/Tab'

const listed = vi.hoisted(() => ({ current: { extensions: [] as Extension[], loaded: false, failure: null as string | null } }))

vi.mock('@/hooks/extensions/useExtensions', () => ({ useExtensions: () => listed.current }))

vi.mock('@/hooks/workspace/useWorkspace', () => ({
  useWorkspace: () => ({ active: { name: 'notes' }, projects: [{ name: 'notes', path: '/home/me/notes' }] }),
}))

vi.mock('@/components/extensions/ExtensionView', () => ({
  ExtensionView: ({
    extension,
    view,
    project,
    root,
    active,
  }: {
    extension: Extension
    view: { id: string }
    project: string
    root?: string
    active: boolean
  }) => `view ${extension.name}/${view.id} of ${project} in ${root} ${active ? 'on show' : 'hidden'}`,
}))

const wordCount: Extension = {
  source: 'project',
  name: 'word-count',
  title: 'Word count',
  permissions: ['docs:read'],
  views: [{ id: 'main', title: 'Word count', icon: 'file', entry: 'index.html', serves: 'checkout' }],
  baseUrl: '/extensions/project/notes/word-count/',
}

const tab: ExtensionTab = {
  kind: 'extension',
  id: 'extension:1',
  source: 'project',
  extension: 'word-count',
  view: 'main',
  title: 'Word count',
  icon: 'file',
  root: 'repo:api',
}

const render = (forTab: ExtensionTab = tab) => renderToStaticMarkup(<ExtensionPane tab={forTab} project="notes" active />)

describe('ExtensionPane', () => {
  beforeEach(() => {
    listed.current = { extensions: [wordCount], loaded: true, failure: null }
  })

  it('shows nothing while the list loads', () => {
    listed.current = { extensions: [], loaded: false, failure: null }
    expect(render()).toBe('')
  })

  it('says an extension no longer listed, or a view it no longer has, is not installed, and where it was looked for', () => {
    listed.current = { extensions: [], loaded: true, failure: null }
    expect(render()).toContain('This extension is no longer installed.')
    expect(render()).toContain('/home/me/notes/extensions/word-count/')
    listed.current = { extensions: [wordCount], loaded: true, failure: null }
    expect(render({ ...tab, view: 'gone' })).toContain('This extension is no longer installed.')
    expect(render({ ...tab, source: 'user' })).toContain('extensions/word-count/ in brood&#x27;s user data folder')
  })

  it('shows the title and the error of an extension that cannot be shown', () => {
    listed.current = { extensions: [{ ...wordCount, views: [], error: 'brood.json names no views.' }], loaded: true, failure: null }
    const markup = render()
    expect(markup).toContain('Word count')
    expect(markup).toMatch(/role="alert"[^>]*>brood.json names no views.</)
  })

  it('hands a healthy view to ExtensionView with its checkout', () => {
    expect(render()).toBe('view word-count/main of notes in repo:api on show')
  })
})
