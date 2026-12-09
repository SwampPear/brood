import { describe, expect, it } from 'vitest'
import { newPassphrase, passphraseOf } from '@/utils/Passphrase'

describe('passphrases', () => {
  it('writes the bytes as hex in groups of four', () => {
    expect(passphraseOf(new Uint8Array([0, 1, 0xab, 0xff, 16, 32]))).toBe('0001-abff-1020')
  })

  it('makes a new one of 128 bits each time', () => {
    const made = newPassphrase()
    expect(made).toMatch(/^([0-9a-f]{4}-){7}[0-9a-f]{4}$/)
    expect(newPassphrase()).not.toBe(made)
  })
})
