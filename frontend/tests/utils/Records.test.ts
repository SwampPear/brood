import { describe, expect, it } from 'vitest'
import { isRecord, withKeyRenamed, withoutKey } from '@/utils/Records'

describe('records', () => {
  it('takes only plain objects for records', () => {
    expect(isRecord({})).toBe(true)
    expect(isRecord([])).toBe(false)
    expect(isRecord(null)).toBe(false)
    expect(isRecord('p')).toBe(false)
  })

  it('drops a key and leaves the rest', () => {
    expect(withoutKey({ p: 1, q: 2 }, 'p')).toEqual({ q: 2 })
    expect(withoutKey({ q: 2 }, 'p')).toEqual({ q: 2 })
  })

  it('moves a value to its new key, and leaves a record without the old key as it was', () => {
    expect(withKeyRenamed({ p: 1, q: 2 }, 'p', 'r')).toEqual({ q: 2, r: 1 })
    const untouched = { q: 2 }
    expect(withKeyRenamed(untouched, 'p', 'r')).toBe(untouched)
  })
})
