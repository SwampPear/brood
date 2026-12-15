import { describe, expect, it } from 'vitest'
import { clearLog, logError, readLog } from '@/utils/core/Log'

describe('log', () => {
  it('keeps errors in order and clears them', () => {
    clearLog()
    logError('a')
    logError('b')
    expect(readLog().map((entry) => entry.message)).toEqual(['a', 'b'])
    clearLog()
    expect(readLog()).toEqual([])
  })

  it('keeps only the last hundred', () => {
    clearLog()
    for (let i = 0; i < 120; i++) logError(String(i))
    expect(readLog()).toHaveLength(100)
    expect(readLog()[0].message).toBe('20')
  })
})
