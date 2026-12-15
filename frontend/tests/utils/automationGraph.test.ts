import { describe, expect, it } from 'vitest'
import type { AutomationNode } from '@/types/Automation'
import { boundsOf, layoutOf, NODE_HEIGHT, NODE_WIDTH } from '@/utils/automations/AutomationGraph'

const node = (name: string, ...after: string[]): AutomationNode => ({ name, after, trigger: null, agent: name })
const graph = [node('nightly'), node('triage', 'nightly'), node('fix', 'triage'), node('report', 'triage', 'fix')]

describe('layoutOf', () => {
  it('lays each node out in the column after the longest chain before it', () => {
    const placed = layoutOf(graph)
    expect(graph.map(({ name }) => placed[name].x)).toEqual([0, 328, 656, 984])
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

describe('boundsOf', () => {
  it('holds every node, and one node’s room when there is none', () => {
    expect(boundsOf([])).toEqual({ x: 0, y: 0, width: NODE_WIDTH, height: NODE_HEIGHT })
    expect(
      boundsOf([
        { x: 0, y: 0 },
        { x: 100, y: 50 },
      ]),
    ).toEqual({ x: 0, y: 0, width: 100 + NODE_WIDTH, height: 50 + NODE_HEIGHT })
  })
})
