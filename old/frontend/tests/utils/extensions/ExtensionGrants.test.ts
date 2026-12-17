import { describe, expect, it } from 'vitest'
import type { Extension } from '@/types/Extension'
import { grantKeyOf, isGranted, parseStoredGrants, withGrant } from '@/utils/extensions/ExtensionGrants'

const extension = (permissions: Extension['permissions'], source: Extension['source'] = 'project'): Extension => ({
  source,
  name: 'word-count',
  title: 'Word count',
  permissions,
  views: [],
  baseUrl: '/extensions/project/notes/word-count/',
})

describe('extension grants', () => {
  it('holds once given, as the sorted list of what was asked for', () => {
    const grants = withGrant({}, extension(['events', 'docs:read']), 'notes')
    expect(grants).toEqual({ 'project:notes:word-count': ['docs:read', 'events'] })
    expect(isGranted(grants, extension(['docs:read', 'events']), 'notes')).toBe(true)
  })

  it('asks again when the manifest asks for more, and not when it asks for less', () => {
    const grants = withGrant({}, extension(['docs:read']), 'notes')
    expect(isGranted(grants, extension(['docs:read', 'docs:write']), 'notes')).toBe(false)
    expect(isGranted(grants, extension([]), 'notes')).toBe(true)
  })

  it("does not carry a project extension's grant to another project", () => {
    const grants = withGrant({}, extension(['docs:read']), 'notes')
    expect(isGranted(grants, extension(['docs:read']), 'work')).toBe(false)
  })

  it("keys the person's own extension by project too, so its grant in one project does not carry to another", () => {
    expect(grantKeyOf(extension([], 'user'), 'notes')).toBe('user:notes:word-count')
    const grants = withGrant({}, extension(['tabs'], 'user'), 'notes')
    expect(isGranted(grants, extension(['tabs'], 'user'), 'work')).toBe(false)
  })

  it('needs no grant for an extension that asks for nothing', () => {
    expect(isGranted({}, extension([]), 'notes')).toBe(true)
  })

  it('reads back only lists of known permissions', () => {
    expect(parseStoredGrants(null)).toEqual({})
    expect(parseStoredGrants('[1]')).toEqual({})
    expect(parseStoredGrants('{"user::a":["tabs","root"],"user::b":"tabs"}')).toEqual({ 'user::a': ['tabs'] })
  })
})

describe('grants of an extension brood ships with', () => {
  it('needs no grant, in any project', () => {
    expect(isGranted({}, extension(['file'], 'builtin'), 'notes')).toBe(true)
    expect(isGranted({}, extension(['file'], 'project'), 'notes')).toBe(false)
  })
})
