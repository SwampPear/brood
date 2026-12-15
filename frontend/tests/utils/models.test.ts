import { describe, expect, it } from 'vitest'
import type { ModelsSettings } from '@/types/Models'
import { changeOf, NO_EDITS } from '@/utils/settings/Models'

const saved: ModelsSettings = {
  hosts: [
    { id: 'openrouter', hasKey: true },
    { id: 'gateway', hasKey: false },
    { id: 'custom', hasKey: false, baseUrl: 'http://localhost:1' },
  ],
  decision: { host: 'openrouter', model: 'jev' },
  reasoning: { host: 'openrouter', model: 'sonnet' },
}

describe('changeOf', () => {
  it('is nothing for what is left or put back as it was', () => {
    expect(changeOf(NO_EDITS, saved)).toBeNull()
    expect(changeOf({ keys: { openrouter: ' ' }, decision: { host: 'openrouter', model: 'jev ' }, baseUrl: 'http://localhost:1' }, saved)).toBeNull()
  })

  it('holds only what was changed, and never removes a key left empty', () => {
    expect(changeOf({ keys: { openrouter: '', gateway: 'vck' }, reasoning: { host: 'gateway', model: 'opus' } }, saved)).toEqual({
      keys: { gateway: 'vck' },
      reasoning: { host: 'gateway', model: 'opus' },
    })
    expect(changeOf({ keys: {}, baseUrl: '' }, saved)).toEqual({ customBaseUrl: '' })
  })
})
