import { describe, expect, it } from 'vitest'
import { metadata } from '../../src/app/layout'

describe('layout', () => {
  it('titles the window brood', () => {
    expect(metadata.title).toBe('brood')
  })
})
