import { describe, expect, it, vi } from 'vitest'
import { metadata } from '@/app/layout'

vi.mock('next/font/google', () => ({
  Outfit: () => ({ variable: '' }),
}))

describe('layout', () => {
  it('titles the window brood', () => {
    expect(metadata.title).toBe('brood')
  })
})
