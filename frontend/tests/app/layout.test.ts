import { describe, expect, it, vi } from 'vitest'
import { metadata } from '../../src/app/layout'

vi.mock('next/font/google', () => ({
  Liter: () => ({ variable: '' }),
  Outfit: () => ({ variable: '' }),
}))

describe('layout', () => {
  it('titles the window brood', () => {
    expect(metadata.title).toBe('brood')
  })
})
