import { describe, expect, it } from 'vitest'
import { readNodes, readPlaces } from '@/utils/automations/AutomationFile'
import { automationModel } from '@/utils/automations/AutomationModel'

const CHAIN = `---
active: false
nodes:
  go: {trigger: manual}
  review: {after: [go], agent: reviewer}
---
`

const model = automationModel([
  { name: 'chooser', isDecision: true },
  { name: 'fixer', isDecision: false },
])
const pick = { at: { x: 0, y: 0 }, dropped: false }
const afterOf = (text: string, name: string) => readNodes(text)?.find((node) => node.name === name)?.after

describe('an automation on the canvas', () => {
  it('adds a step picked after the node selected, and one dropped where it was dropped', () => {
    const { document, selected } = model.withInserted(CHAIN, { ...pick, kind: 'agent', selected: 'review' })
    expect(selected).toEqual(['step'])
    expect(document).toBe(CHAIN.replace('reviewer}\n', 'reviewer}\n  step: {after: [review], agent: fixer}\n'))
    const dropped = model.withInserted(CHAIN, { kind: 'agent', at: { x: 500, y: 100 }, dropped: true, selected: 'review' }).document
    expect(afterOf(dropped, 'step')).toEqual([])
    expect(readPlaces(dropped)).toEqual({ step: { x: 384, y: 64 } })
  })

  it('adds a step apart when the node selected goes on to another, and a trigger always', () => {
    expect(afterOf(model.withInserted(CHAIN, { ...pick, kind: 'agent', selected: 'go' }).document, 'step')).toEqual([])
    const { document, selected } = model.withInserted(CHAIN, { ...pick, kind: 'issue', selected: 'review' })
    expect(document).toContain('  trigger: {trigger: {github: {"on": issue, repo: ""}}}\n')
    expect(selected).toEqual(['trigger'])
  })

  it('links by the side a line was drawn from, and says why it cannot', () => {
    const { document } = model.withInserted(CHAIN, { ...pick, kind: 'agent', selected: null })
    const [review, step] = ['review', 'step']
    expect(afterOf(model.withLink(document, { id: review, side: 'right' }, { id: step, side: 'left' }).document, step)).toEqual([review])
    expect(afterOf(model.withLink(document, { id: step, side: 'left' }, { id: review, side: 'top' }).document, step)).toEqual([review])
    expect(() => model.withLink(document, { id: 'go', side: 'right' }, { id: step, side: 'left' })).toThrow('go goes on to review already')
  })

  it('removes a link alone, or a node with its links', () => {
    expect(afterOf(model.without(CHAIN, model.linkIdsOf(CHAIN)), 'review')).toEqual([])
    expect(model.without(CHAIN, ['go', ...model.linkIdsOf(CHAIN)])).toBe(CHAIN.replace('  go: {trigger: manual}\n', '').replace('[go]', '[]'))
  })

  it('pastes copies under names not taken, with the links among them', () => {
    const { document, selected } = model.withPasted(CHAIN, model.copyOf(CHAIN, ['go', 'review']), 16)
    expect(selected).toEqual(['go 2', 'review 2'])
    expect(afterOf(document, 'review 2')).toEqual(['go 2'])
    expect(readPlaces(document)).toEqual({ 'go 2': { x: 16, y: 16 }, 'review 2': { x: 336, y: 16 } })
    expect(afterOf(model.withPasted(CHAIN, model.copyOf(CHAIN, ['review']), 16).document, 'review 2')).toEqual([])
  })
})
