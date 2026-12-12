import { describe, expect, it } from 'vitest'
import { parseStored } from '@/utils/core/Stored'

describe('stored values', () => {
  it('reads what parses and gives null for the rest', () => {
    expect(parseStored(null)).toBeNull()
    expect(parseStored('{not json')).toBeNull()
    expect(parseStored('{"p":1}')).toEqual({ p: 1 })
    expect(parseStored('260')).toBe(260)
  })
})
