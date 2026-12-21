import { describe, expect, it } from 'vitest'
import type { AutomationNode } from '@/types/Automation'
import { layoutOf, linkRefusalOf, nameRefusalOf, unusedNodeName } from '@/utils/automations/AutomationGraph'

const node = (name: string, ...after: string[]): AutomationNode => ({ name, after, trigger: null, agent: name, automation: null, output: false })
const graph = [node('nightly'), node('triage', 'nightly'), node('fix', 'triage'), node('report', 'triage', 'fix')]

describe('layoutOf', () => {
  it('lays each node out in the column after the longest chain before it', () => {
    const placed = layoutOf(graph)
    expect(graph.map(({ name }) => placed[name].x)).toEqual([0, 320, 640, 960])
  })

  it('stacks nodes of one column in the file order, centred on the tallest column', () => {
    const placed = layoutOf([node('nightly'), node('a', 'nightly'), node('b', 'nightly')])
    expect(placed.a.y).toBeLessThan(placed.b.y)
    expect(placed.nightly.y).toBe((placed.a.y + placed.b.y) / 2)
  })

  it('still lays out a file whose links loop or name no node', () => {
    expect(Object.keys(layoutOf([node('a', 'b'), node('b', 'a'), node('c', 'ghost')])).sort()).toEqual(['a', 'b', 'c'])
  })
})

describe('linkRefusalOf', () => {
  const chain = [{ ...node('go'), trigger: { kind: 'manual' as const }, agent: null }, node('review', 'go'), node('fix', 'review'), node('report')]

  it('lets a step come after the last of a chain', () => {
    expect(linkRefusalOf(chain, ['router'], 'fix', 'report')).toBeNull()
    expect(linkRefusalOf(chain, ['router'], 'review', 'fix')).toBeNull()
  })

  it('refuses a loop, a node before a trigger, and a second node after one', () => {
    expect(linkRefusalOf(chain, ['router'], 'fix', 'review')).toBe('review would come after itself.')
    expect(linkRefusalOf(chain, ['router'], 'fix', 'fix')).toBe('fix would come after itself.')
    expect(linkRefusalOf(chain, ['router'], 'report', 'go')).toContain('nothing comes before it')
    expect(linkRefusalOf(chain, ['router'], 'review', 'report')).toBe(
      'review goes on to fix already, and only a step that runs a decision goes on to more than one node.',
    )
  })

  it('lets a step whose agent is a decision go on to more than one', () => {
    const routed = [...chain, { ...node('route', 'report'), agent: 'router' }, node('quick', 'route'), node('plan')]
    expect(linkRefusalOf(routed, ['router'], 'route', 'plan')).toBeNull()
    expect(linkRefusalOf(routed, [], 'route', 'plan')).toContain('route goes on to quick already')
  })
})

describe('node names', () => {
  it('refuses an empty one, a comma and a name taken', () => {
    expect(nameRefusalOf(graph, 'fix', 'mend')).toBeNull()
    expect(nameRefusalOf(graph, 'fix', 'fix')).toBeNull()
    for (const name of ['', 'a, b']) expect(nameRefusalOf(graph, 'fix', name)).toContain('no comma')
    expect(nameRefusalOf(graph, 'fix', 'report')).toBe('Another node is named report.')
  })

  it('counts up to a name not taken', () => {
    expect(unusedNodeName(graph, 'step')).toBe('step')
    expect(unusedNodeName([...graph, node('fix 2')], 'fix')).toBe('fix 3')
  })
})
