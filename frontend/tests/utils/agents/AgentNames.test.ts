import { describe, expect, it } from 'vitest'
import { isAgentNameTaken, untitledAgentName } from '@/utils/agents/AgentNames'

describe('agent names', () => {
  it('counts a name taken whatever its case, since a disk that ignores case holds one file for both', () => {
    expect(isAgentNameTaken(['Untitled'], 'untitled')).toBe(true)
    expect(isAgentNameTaken(['Untitled'], 'triage')).toBe(false)
  })

  it('numbers an untitled agent past every name taken', () => {
    expect(untitledAgentName([])).toBe('Untitled')
    expect(untitledAgentName(['untitled', 'Untitled 2'])).toBe('Untitled 3')
  })
})
