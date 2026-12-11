import { describe, expect, it } from 'vitest'
import { ansiSegmentsOf } from '@/utils/notebook/Ansi'

describe('ANSI colours', () => {
  it('leaves text with no escapes as one plain run', () => {
    expect(ansiSegmentsOf('plain')).toEqual([{ text: 'plain', style: {} }])
    expect(ansiSegmentsOf('')).toEqual([])
  })

  it('colours a Python traceback line and resets after it', () => {
    expect(ansiSegmentsOf('\x1b[0;31mZeroDivisionError\x1b[0m: division by zero')).toEqual([
      { text: 'ZeroDivisionError', style: { color: '#cd3131' } },
      { text: ': division by zero', style: {} },
    ])
  })

  it('reads bold, bright, background, 256 and true colours', () => {
    expect(ansiSegmentsOf('\x1b[1;92;44ma\x1b[22;39mb')).toEqual([
      { text: 'a', style: { bold: true, color: '#23b37b', background: '#2472c8' } },
      { text: 'b', style: { background: '#2472c8' } },
    ])
    expect(ansiSegmentsOf('\x1b[38;5;196ma\x1b[48;2;1;2;3mb\x1b[38;5;240mc')).toEqual([
      { text: 'a', style: { color: 'rgb(255, 0, 0)' } },
      { text: 'b', style: { color: 'rgb(255, 0, 0)', background: 'rgb(1, 2, 3)' } },
      { text: 'c', style: { color: 'rgb(88, 88, 88)', background: 'rgb(1, 2, 3)' } },
    ])
  })

  it('takes an empty code for a reset', () => {
    expect(ansiSegmentsOf('\x1b[31ma\x1b[mb')).toEqual([
      { text: 'a', style: { color: '#cd3131' } },
      { text: 'b', style: {} },
    ])
  })

  it('drops escapes that are not colours', () => {
    expect(ansiSegmentsOf('a\x1b[2Kb\x1b]0;title\x07c\x1b=d')).toEqual([
      { text: 'a', style: {} },
      { text: 'b', style: {} },
      { text: 'c', style: {} },
      { text: 'd', style: {} },
    ])
  })
})
