import { describe, expect, it } from 'vitest'
import { isFileNameTaken, untitledFileName } from '@/utils/core/FileNames'

describe('file names', () => {
  it('counts a name taken whatever its case, since a disk that ignores case holds one file for both', () => {
    expect(isFileNameTaken(['Untitled'], 'untitled')).toBe(true)
    expect(isFileNameTaken(['Untitled'], 'triage')).toBe(false)
  })

  it('numbers an untitled file past every name taken', () => {
    expect(untitledFileName([])).toBe('Untitled')
    expect(untitledFileName(['untitled', 'Untitled 2'])).toBe('Untitled 3')
  })
})
