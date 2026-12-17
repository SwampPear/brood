import { describe, expect, it } from 'vitest'
import { asDecision, readAgentText, withInstructions, withModel, withTerminalAgent } from '@/utils/agents/AgentFile'
import { AGENT_FILES } from '@/utils/agents/Agents'

const TIDY = '---\nterminalAgent: claude\nmodel: "opus"\n---\n\nTidy.\n'

describe('an agent’s file', () => {
  it('is read as what runs it and what that is told', () => {
    expect(readAgentText(TIDY)).toEqual({ isDecision: false, terminalAgent: 'claude', model: 'opus', instructions: 'Tidy.' })
    expect(readAgentText(AGENT_FILES.newText)).toEqual({ isDecision: false, terminalAgent: 'claude', model: '', instructions: '' })
    expect(readAgentText('Tidy.\n')).toEqual({ isDecision: false, terminalAgent: '', model: '', instructions: 'Tidy.' })
  })

  it('reads back exactly the instructions written, so nothing typed is lost', () => {
    for (const text of [TIDY, AGENT_FILES.newText, '---\nterminalAgent: claude\n---', 'Tidy.', '---\r\nterminalAgent: claude\r\n---\r\nTidy.\r\n'])
      for (const typed of ['', ' ', 'One\n', 'One\n\n', '\nOne', 'One\n\n---\n\nTwo $& '])
        expect(readAgentText(withInstructions(text, typed)).instructions).toBe(typed)
  })

  it('is written with the blank line a person would leave', () => {
    expect(withInstructions(AGENT_FILES.newText, 'Sort.')).toBe('---\nterminalAgent: claude\n---\n\nSort.\n')
  })

  it('loses its model with the terminal agent it was chosen for', () => {
    expect(withTerminalAgent(TIDY, 'codex')).toBe('---\nterminalAgent: codex\n---\n\nTidy.\n')
    expect(withModel(TIDY, 'haiku')).toBe('---\nterminalAgent: claude\nmodel: haiku\n---\n\nTidy.\n')
    expect(withModel(TIDY, '')).toBe('---\nterminalAgent: claude\n---\n\nTidy.\n')
  })

  it('is a decision or run by a terminal agent, and never both', () => {
    const decision = asDecision(TIDY)
    expect(decision).toBe('---\ntype: decision\n---\n\nTidy.\n')
    expect(readAgentText(decision).isDecision).toBe(true)
    expect(withTerminalAgent(decision, 'claude')).toBe('---\nterminalAgent: claude\n---\n\nTidy.\n')
  })

  it('keeps the lines the form does not show', () => {
    const scheduled = '---\nactive: true\nterminalAgent: claude\ntriggers:\n  - model: x\n---\nTidy.\n'
    expect(withModel(scheduled, 'opus')).toBe('---\nactive: true\nterminalAgent: claude\ntriggers:\n  - model: x\nmodel: opus\n---\nTidy.\n')
  })

  it('is given frontmatter when it has none', () => {
    expect(withTerminalAgent('Tidy.\n', 'muse')).toBe('---\nterminalAgent: muse\n---\n\nTidy.\n')
  })
})
