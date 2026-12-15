import { describe, expect, it } from 'vitest'
import type { AutomationNode } from '@/types/Automation'
import {
  boundsOf,
  comesAfter,
  isDecisionStep,
  layoutOf,
  linkRefusalOf,
  nameRefusalOf,
  NODE_HEIGHT,
  NODE_WIDTH,
  takesAnotherFollower,
  unusedNodeName,
  withLink,
  withNodeRenamed,
  withoutNode,
} from '@/utils/automations/AutomationGraph'

const node = (name: string, ...after: string[]): AutomationNode => ({ name, after, agent: name })
const trigger: AutomationNode = { name: 'nightly', after: [], trigger: { kind: 'every', config: '24h' } }
const graph = [trigger, node('triage', 'nightly'), node('fix', 'triage'), node('report', 'triage', 'fix')]
const routed = [node('triage'), { name: 'route', after: ['triage'], agent: 'router' }, node('fix', 'route'), node('plan', 'route'), node('more')]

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
    expect(linkRefusalOf(graph, 'report', 'triage', [])).toBe('triage would come after itself.')
    expect(linkRefusalOf(graph, 'fix', 'fix', [])).toBe('fix would come after itself.')
    expect(linkRefusalOf(graph, 'triage', 'nightly', [])).toMatch(/trigger/)
    expect(linkRefusalOf(graph, 'report', 'fix', [])).toBe('fix would come after itself.')
    expect(withLink(graph, 'nightly', 'fix').find((one) => one.name === 'fix')?.after).toEqual(['triage', 'nightly'])
  })

  it('carries a renamed node through every link, and takes a removed one out of them', () => {
    const renamed = withNodeRenamed(graph, 'triage', 'sort')
    expect(renamed.map((one) => one.name)).toEqual(['nightly', 'sort', 'fix', 'report'])
    expect(renamed.find((one) => one.name === 'report')?.after).toEqual(['sort', 'fix'])
    expect(withoutNode(graph, 'fix').find((one) => one.name === 'report')?.after).toEqual(['triage'])
  })

  it('lets only a step that runs a decision agent go on to more than one node', () => {
    expect(routed.map((one) => isDecisionStep(one, ['router']))).toEqual([false, true, false, false, false])
    expect(linkRefusalOf(routed, 'route', 'more', ['router'])).toBeNull()
    expect(linkRefusalOf(routed, 'route', 'more', [])).toBe(
      'Only a step that runs a decision agent goes on to more than one node: put one after route.',
    )
    expect(linkRefusalOf(routed, 'triage', 'more', ['router'])).toBe(
      'Only a step that runs a decision agent goes on to more than one node: put one after triage.',
    )
    expect(linkRefusalOf(routed, 'triage', 'route', ['router'])).toBeNull()
    expect(linkRefusalOf(routed, 'fix', 'more', ['router'])).toBeNull()
    expect(takesAnotherFollower(routed, 'triage', ['router'])).toBe(false)
    expect(takesAnotherFollower(routed, 'route', ['router'])).toBe(true)
    expect(takesAnotherFollower(routed, 'plan', ['router'])).toBe(true)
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
