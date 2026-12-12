import { describe, expect, it } from 'vitest'
import type { AutomationNode } from '@/types/Automation'
import {
  boundsOf,
  comesAfter,
  layoutOf,
  linkRefusalOf,
  nameRefusalOf,
  NODE_HEIGHT,
  NODE_WIDTH,
  unusedNodeName,
  withLink,
  withNodeRenamed,
  withoutNode,
} from '@/utils/automations/AutomationGraph'

const node = (name: string, ...after: string[]): AutomationNode => ({ name, after, agent: name })
const trigger: AutomationNode = { name: 'nightly', after: [], trigger: { kind: 'every', config: '24h' } }
const graph = [trigger, node('triage', 'nightly'), node('fix', 'triage'), node('report', 'triage', 'fix')]

describe('AutomationGraph', () => {
  it('lays each node out in the column after the longest chain before it', () => {
    const placed = layoutOf(graph)
    expect([placed.nightly?.x, placed.triage?.x, placed.fix?.x]).toEqual([0, 328, 656])
    expect(placed.report?.x).toBe(984)
  })

  it('stacks nodes of one column in the file order, centred on the tallest column', () => {
    const placed = layoutOf([trigger, node('a', 'nightly'), node('b', 'nightly')])
    expect(placed.a?.y).toBeLessThan(placed.b?.y ?? 0)
    expect(placed.nightly?.y).toBe(((placed.a?.y ?? 0) + (placed.b?.y ?? 0)) / 2)
  })

  it('still lays out a draft whose links loop', () => {
    expect(Object.keys(layoutOf([node('a', 'b'), node('b', 'a')])).sort()).toEqual(['a', 'b'])
  })

  it('refuses a link that would loop, or come before a trigger', () => {
    expect(comesAfter(graph, 'report', 'nightly')).toBe(true)
    expect(linkRefusalOf(graph, 'report', 'triage')).toBe('triage would come after itself.')
    expect(linkRefusalOf(graph, 'fix', 'fix')).toBe('fix would come after itself.')
    expect(linkRefusalOf(graph, 'triage', 'nightly')).toMatch(/trigger/)
    expect(linkRefusalOf(graph, 'nightly', 'fix')).toBeNull()
    expect(withLink(graph, 'nightly', 'fix').find((one) => one.name === 'fix')?.after).toEqual(['triage', 'nightly'])
  })

  it('carries a renamed node through every link, and takes a removed one out of them', () => {
    const renamed = withNodeRenamed(graph, 'triage', 'sort')
    expect(renamed.map((one) => one.name)).toEqual(['nightly', 'sort', 'fix', 'report'])
    expect(renamed.find((one) => one.name === 'report')?.after).toEqual(['sort', 'fix'])
    expect(withoutNode(graph, 'fix').find((one) => one.name === 'report')?.after).toEqual(['triage'])
  })

  it('names a new node past the names taken', () => {
    expect(unusedNodeName([node('step'), node('step 2')], 'step')).toBe('step 3')
  })

  it('bounds every node placed, and one node when none is', () => {
    expect(boundsOf([])).toEqual({ x: 0, y: 0, width: NODE_WIDTH, height: NODE_HEIGHT })
    expect(
      boundsOf([
        { x: 10, y: 20 },
        { x: 110, y: 0 },
      ]),
    ).toEqual({ x: 10, y: 0, width: 100 + NODE_WIDTH, height: 20 + NODE_HEIGHT })
  })

  it('refuses a node name that is empty, holds a comma, or is taken by another node', () => {
    expect(nameRefusalOf(graph, 'fix', ' ')).toBe('Name it with no comma.')
    expect(nameRefusalOf(graph, 'fix', 'a,b')).toBe('Name it with no comma.')
    expect(nameRefusalOf(graph, 'fix', 'triage')).toBe('triage is taken.')
    expect(nameRefusalOf(graph, 'fix', 'fix')).toBeNull()
  })
})
