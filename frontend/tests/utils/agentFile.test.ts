import { describe, expect, it } from 'vitest'
import { NEW_AGENT_TEXT, readAgentText, withInstructions, withModel, withTerminalAgent } from '@/utils/agents/AgentFile'

const TIDY = '---\nterminalAgent: claude\nmodel: "opus"\n---\n\nTidy.\n'

describe('an agent’s file', () => {
  it('is read as what runs it and what that is told', () => {
    expect(readAgentText(TIDY)).toEqual({ terminalAgent: 'claude', model: 'opus', instructions: 'Tidy.' })
    expect(readAgentText(NEW_AGENT_TEXT)).toEqual({ terminalAgent: 'claude', model: '', instructions: '' })
    expect(readAgentText('Tidy.\n')).toEqual({ terminalAgent: '', model: '', instructions: 'Tidy.' })
  })

  it('reads back exactly the instructions written, so nothing typed is lost', () => {
    for (const text of [TIDY, NEW_AGENT_TEXT, '---\nterminalAgent: claude\n---', 'Tidy.', '---\r\nterminalAgent: claude\r\n---\r\nTidy.\r\n'])
      for (const typed of ['', ' ', 'One\n', 'One\n\n', '\nOne', 'One\n\n---\n\nTwo $& '])
        expect(readAgentText(withInstructions(text, typed)).instructions).toBe(typed)
  })

  it('is written with the blank line a person would leave', () => {
    expect(withInstructions(NEW_AGENT_TEXT, 'Sort.')).toBe('---\nterminalAgent: claude\n---\n\nSort.\n')
  })

  it('loses its model with the terminal agent it was chosen for', () => {
    expect(withTerminalAgent(TIDY, 'codex')).toBe('---\nterminalAgent: codex\n---\n\nTidy.\n')
    expect(withModel(TIDY, 'haiku')).toBe('---\nterminalAgent: claude\nmodel: haiku\n---\n\nTidy.\n')
    expect(withModel(TIDY, '')).toBe('---\nterminalAgent: claude\n---\n\nTidy.\n')
  })

  it('keeps the lines the form does not show', () => {
    const scheduled = '---\nactive: true\nterminalAgent: claude\ntriggers:\n  - model: x\n---\nTidy.\n'
    expect(withModel(scheduled, 'opus')).toBe('---\nactive: true\nterminalAgent: claude\ntriggers:\n  - model: x\nmodel: opus\n---\nTidy.\n')
  })

  it('is given frontmatter when it has none', () => {
    expect(withTerminalAgent('Tidy.\n', 'muse')).toBe('---\nterminalAgent: muse\n---\n\nTidy.\n')
  })
})
