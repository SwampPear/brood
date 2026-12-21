import { describe, expect, it } from 'vitest'
import {
  isActive,
  readNodes,
  readPlaces,
  withActive,
  withAgent,
  withLink,
  withNodeRenamed,
  withNodes,
  withoutLink,
  withoutNodes,
  withPlaces,
  withAutomation,
  withTrigger,
} from '@/utils/automations/AutomationFile'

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
    const trigger = (name: string, one: object) => ({ name, after: [], trigger: one, agent: null, automation: null, output: false })
    expect(readNodes(REVIEW)).toEqual([
      { name: 'review', after: ['trigger'], trigger: null, agent: 'PR Review', automation: null, output: false },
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
      expect(readNodes(`---\nnodes:\n  a: ${node}\n---\n`)).toEqual([
        { name: 'a', after: [], trigger: null, agent: null, automation: null, output: false },
      ])
  })

  it('reads a key written twice as the last, as the daemon does', () => {
    expect(readNodes('---\nactive: false\nactive: true\nnodes:\n  a: {agent: x, agent: y}\n---\n')).toEqual([
      { name: 'a', after: [], trigger: null, agent: 'y', automation: null, output: false },
    ])
  })

  it('does not read what is not a map of nodes, or not YAML', () => {
    for (const nodes of ['[a]', '{a: {', 'x']) expect(readNodes(`---\nnodes: ${nodes}\n---\n`)).toBeNull()
    expect(readNodes('---\nnodes:\n  a: {agent: x}\n  a: {agent: y}\n---\n')).toBeNull()
  })
})

describe('nested automations', () => {
  const NESTED = '---\nnodes:\n  in: {trigger: input}\n  run: {after: [in], automation: ops/inner}\n  out: {after: [run], output: true}\n---\n'
  const none = { trigger: null, agent: null, automation: null, output: false }

  it('reads an input, a step that runs an automation, and an output', () => {
    expect(readNodes(NESTED)).toEqual([
      { ...none, name: 'in', after: [], trigger: { kind: 'input' } },
      { ...none, name: 'run', after: ['in'], automation: 'ops/inner' },
      { ...none, name: 'out', after: ['run'], output: true },
    ])
  })

  it('writes them back as they read', () => {
    const added = withNodes('---\nnodes: {}\n---\n', readNodes(NESTED) ?? [])
    expect(readNodes(added)).toEqual(readNodes(NESTED))
    expect(added).toContain('in: {trigger: input}')
    expect(added).toContain('out: {after: [run], output: true}')
  })

  it('changes the automation a step runs on its line alone', () => {
    expect(withAutomation(NESTED, 'run', 'other')).toBe(NESTED.replace('ops/inner', 'other'))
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

// Nodes written over several lines, as a person might.
const TALL = `---
nodes:
    # First, look.
    review:
        agent: "PR Review"
        after:
        - trigger
    # Then mend.
    fix:
        after: [review] # once reviewed
        agent: PR Fix
    trigger:
        trigger:
            every: 1h
active: true # on
---
Notes.
`

const step = (name: string, agent: string, ...after: string[]) => ({ name, after, trigger: null, agent, automation: null, output: false })

describe('edits', () => {
  it('change one field and keep every other line', () => {
    expect(withAgent(REVIEW, 'review', 'Other')).toBe(REVIEW.replace('PR Review', 'Other'))
    expect(withTrigger(REVIEW, 'nightly', { kind: 'every', every: '2h' })).toBe(REVIEW.replace('24h', '2h'))
    expect(withTrigger(REVIEW, 'trigger', { kind: 'github', on: 'issue', repo: 'a/b' })).toBe(
      REVIEW.replace('pull_request, repo: swamppear/brood', 'issue, repo: a/b'),
    )
    expect(withAgent(TALL, 'review', 'Other')).toBe(TALL.replace('"PR Review"', 'Other'))
    expect(withTrigger(TALL, 'trigger', { kind: 'every', every: '2h' })).toBe(TALL.replace('trigger:\n            every: 1h', 'trigger: {every: 2h}'))
  })

  it('make and cut links, however the node is written', () => {
    expect(withoutLink(REVIEW, 'trigger', 'review')).toBe(REVIEW.replace('[trigger]', '[]'))
    expect(withLink(withoutLink(REVIEW, 'trigger', 'review'), 'by hand', 'review')).toBe(REVIEW.replace('[trigger]', '[by hand]'))
    expect(withLink(TALL, 'fix', 'review')).toBe(TALL.replace('after:\n        - trigger', 'after: [trigger, fix]'))
    const block = '---\nnodes:\n  a:\n    agent: x # runs\n  b: {agent: y}\n---\n'
    expect(withLink(block, 'b', 'a')).toBe(block.replace('    agent: x', '    after: [b]\n    agent: x'))
    expect(withLink(block, 'a', 'b')).toBe(block.replace('{agent: y}', '{after: [a], agent: y}'))
  })

  it('add nodes after those there, at their indent', () => {
    const added = step('fix', 'PR Fix', 'review')
    expect(withNodes(REVIEW, [added])).toBe(REVIEW.replace('brood}}}\n', 'brood}}}\n  fix: {after: [review], agent: PR Fix}\n'))
    expect(withNodes(TALL, [step('report', 'Report', 'fix')])).toBe(
      TALL.replace('every: 1h\n', 'every: 1h\n    report: {after: [fix], agent: Report}\n'),
    )
    for (const empty of ['---\nnodes: {}\n---\n', '---\nnodes:\n---\n', '---\n---\n'])
      expect(withNodes(empty, [step('a', 'x')])).toBe('---\nnodes:\n  a: {agent: x}\n---\n')
    expect(withNodes('---\nnodes: {a: {agent: x}}\n---\n', [step('b', 'z', 'a')])).toBe(
      '---\nnodes:\n  a: {agent: x}\n  b: {after: [a], agent: z}\n---\n',
    )
  })

  it('remove nodes with their lines, their links and their places', () => {
    expect(withoutNodes(REVIEW, ['by hand'])).toBe(REVIEW.replace(/  by hand.*\n/, ''))
    const placed = withPlaces(TALL, { review: { x: 0, y: 16 }, fix: { x: 320, y: 0 } })
    expect(withoutNodes(placed, ['review'])).toBe(
      placed
        .replace(/    review:[^#]*/, '    ')
        .replace('[review] # once', '[] # once')
        .replace('  review: [0, 16]\n', ''),
    )
    expect(withoutNodes('---\nnodes:\n  a: {agent: x}\n---\n', ['a'])).toBe('---\nnodes: {}\n---\n')
    expect(withoutNodes('---\nnodes: {a: {agent: x}, b: {after: [a], agent: z}}\n---\n', ['a'])).toBe('---\nnodes: {b: {agent: z}}\n---\n')
    expect(withoutNodes(REVIEW, ['ghost'])).toBe(REVIEW)
  })

  it('rename a node with its links and its place', () => {
    const placed = withPlaces(REVIEW, { trigger: { x: 0, y: 16 } })
    expect(withNodeRenamed(placed, 'trigger', 'opened')).toBe(
      placed.replace('[trigger]', '[opened]').replace('  trigger: {trigger', '  opened: {trigger').replace('trigger: [0, 16]', 'opened: [0, 16]'),
    )
  })

  it('put in quotes a word that would not read as itself', () => {
    for (const name of ['on', 'true', '12', 'a: b', '#1', "it's", 'a "b"', '{x}', ' led', 'null', '- a']) {
      const text = withNodes('---\nnodes: {}\n---\n', [step(name, name), step('next', 'x', name)])
      expect(readNodes(text)).toEqual([step(name, name), step('next', 'x', name)])
      expect(readNodes(withNodeRenamed(text, 'next', `${name} 2`))?.[1].name).toBe(`${name} 2`)
    }
  })
})

describe('places', () => {
  it('are written after the rest, rewritten alone, and taken out with the last', () => {
    const placed = withPlaces(TALL, { review: { x: -16, y: 32 } })
    expect(placed).toBe(TALL.replace('on\n---', 'on\nlayout:\n  review: [-16, 32]\n---'))
    expect(readPlaces(placed)).toEqual({ review: { x: -16, y: 32 } })
    expect(withPlaces(placed, {})).toBe(TALL)
    expect(readPlaces('---\nlayout: {a: [1], b: x, c: [1, 2]}\n---\n')).toEqual({ c: { x: 1, y: 2 } })
  })
})
