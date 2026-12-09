import { describe, expect, it } from 'vitest'
import { newPanelShell, panelShellOf, parseStoredPanelShells } from '@/utils/PanelShells'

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
    expect(parseStoredPanelShells(JSON.stringify({ p: 'panel:1', 'you/p': 'panel:2' }))).toEqual({ p: 'panel:1' })
  })

  it('keeps the panel name for its plain shell and names each agent after it', () => {
    expect(panelShellOf('panel:1', 'shell')).toBe('panel:1')
    expect(panelShellOf('panel:1', 'claude')).toBe('panel:1:claude')
  })
})
