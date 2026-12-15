import { describe, expect, it } from 'vitest'
import { isActive, readNodes, withActive } from '@/utils/automations/AutomationFile'

const REVIEW = `---
# Reviews each pull request.
active: true
nodes:
  review: {after: [trigger], agent: PR Review}
  by hand:   { trigger: manual } # for now
  nightly: {trigger: {every: 24h}}
  trigger: {trigger: {github: {"on": pull_request, repo: swamppear/brood}}}
---

Notes.
`

describe('readNodes', () => {
  it('reads the nodes in the order of the file', () => {
    const trigger = (name: string, one: object) => ({ name, after: [], trigger: one, agent: null })
    expect(readNodes(REVIEW)).toEqual([
      { name: 'review', after: ['trigger'], trigger: null, agent: 'PR Review' },
      trigger('by hand', { kind: 'manual' }),
      trigger('nightly', { kind: 'every', every: '24h' }),
      trigger('trigger', { kind: 'github', on: 'pull_request', repo: 'swamppear/brood' }),
    ])
    expect(readNodes('---\nnodes:\n  b: {agent: x}\n  1: {agent: x}\n---\n')?.map((node) => node.name)).toEqual(['b', '1'])
  })

  it('reads no nodes from a file that has none yet', () => {
    for (const text of ['---\nnodes: {}\n---\n', '---\nnodes:\n---\n', '---\n---\n', 'Notes.']) expect(readNodes(text)).toEqual([])
  })

  it('reads a node written wrong as neither a trigger nor a step', () => {
    for (const node of ['', '{}', 'x', '{trigger: {hourly: true}}', '{agent: [x]}'])
      expect(readNodes(`---\nnodes:\n  a: ${node}\n---\n`)).toEqual([{ name: 'a', after: [], trigger: null, agent: null }])
  })

  it('does not read what is not a map of nodes, or not YAML', () => {
    for (const nodes of ['[a]', '{a: {', 'x']) expect(readNodes(`---\nnodes: ${nodes}\n---\n`)).toBeNull()
    expect(readNodes('---\nnodes:\n  a: {agent: x}\n  a: {agent: y}\n---\n')).toBeNull()
  })
})

describe('withActive', () => {
  it('changes that line alone', () => {
    expect(isActive(REVIEW)).toBe(true)
    const off = withActive(REVIEW, false)
    expect(off).toBe(REVIEW.replace('active: true', 'active: false'))
    expect(isActive(off)).toBe(false)
    expect(withActive('---\nnodes: {}\n---\n', true)).toBe('---\nnodes: {}\nactive: true\n---\n')
  })
})
