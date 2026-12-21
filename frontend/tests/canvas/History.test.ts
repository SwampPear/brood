import { describe, expect, it } from 'vitest'
import { commit, historyOf, redo, replace, undo } from '@/canvas/History'

describe('history', () => {
  it('starts with nothing to undo or redo', () => {
    expect(historyOf('a')).toEqual({ past: [], present: 'a', future: [] })
  })

  it('makes a drag one undo step: frames replace, the stop commits', () => {
    const start = historyOf({ x: 0 })
    const dragging = replace(replace(start, { x: 16 }), { x: 32 })
    const dropped = commit(dragging, { x: 48 })
    expect(dropped.past).toEqual([{ x: 32 }])
    const framesReplacedFromStart = commit(replace(start, start.present), { x: 48 })
    expect(undo(framesReplacedFromStart).present).toEqual({ x: 0 })
  })

  it('undoes and redoes in order', () => {
    const history = commit(commit(historyOf('a'), 'b'), 'c')
    expect(undo(history).present).toBe('b')
    expect(undo(undo(history)).present).toBe('a')
    expect(redo(undo(undo(history)))).toEqual({ past: ['a'], present: 'b', future: ['c'] })
    expect(redo(redo(undo(undo(history))))).toEqual(history)
  })

  it('clears what could be redone when a new step is committed', () => {
    const undone = undo(commit(historyOf('a'), 'b'))
    expect(commit(undone, 'c')).toEqual({ past: ['a'], present: 'c', future: [] })
  })

  it('replaces the present without touching past or future', () => {
    const undone = undo(commit(historyOf('a'), 'b'))
    expect(replace(undone, 'z')).toEqual({ past: [], present: 'z', future: ['b'] })
  })

  it('gives back the same history when there is nothing to undo or redo', () => {
    const history = historyOf('a')
    expect(undo(history)).toBe(history)
    expect(redo(history)).toBe(history)
  })

  it('keeps the last 200 steps', () => {
    let history = historyOf(0)
    for (let step = 1; step <= 250; step++) history = commit(history, step)
    expect(history.past).toHaveLength(200)
    expect(history.past[0]).toBe(50)
    expect(history.past.at(-1)).toBe(249)
  })
})
