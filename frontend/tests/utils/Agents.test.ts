import { describe, expect, it } from 'vitest'
import { AGENT_IDS } from '@/types/Agent'
import { AGENTS, isAgentId } from '@/utils/Agents'

describe('agents', () => {
  it('knows its agents by id', () => {
    expect(isAgentId('muse')).toBe(true)
    expect(isAgentId('nobody')).toBe(false)
  })

  it('names and marks every agent', () => {
    for (const id of AGENT_IDS) expect(AGENTS[id].label).not.toBe('')
  })
})
