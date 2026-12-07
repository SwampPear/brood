import { describe, expect, it } from 'vitest'
import { newPanelShell, parseStoredPanelShells } from '@/utils/PanelShells'

describe('panel shells', () => {
  it('names each panel shell apart', () => {
    expect(newPanelShell()).toMatch(/^panel:/)
    expect(newPanelShell()).not.toBe(newPanelShell())
  })

  it('reads back only names it can use', () => {
    expect(parseStoredPanelShells(null)).toEqual({})
    expect(parseStoredPanelShells('{not json')).toEqual({})
    expect(parseStoredPanelShells('[]')).toEqual({})
    expect(parseStoredPanelShells(JSON.stringify({ p: 'panel:1', q: 2 }))).toEqual({ p: 'panel:1' })
  })
})
