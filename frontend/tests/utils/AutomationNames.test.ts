import { describe, expect, it } from 'vitest'
import { isAutomationNameTaken, untitledAutomationName } from '@/utils/AutomationNames'

describe('automation names', () => {
  it('counts a name taken whatever its case, since a disk that ignores case holds one file for both', () => {
    expect(isAutomationNameTaken(['Untitled'], 'untitled')).toBe(true)
    expect(isAutomationNameTaken(['Untitled'], 'triage')).toBe(false)
  })

  it('numbers an untitled automation past every name taken', () => {
    expect(untitledAutomationName([])).toBe('Untitled')
    expect(untitledAutomationName(['untitled', 'Untitled 2'])).toBe('Untitled 3')
  })
})
