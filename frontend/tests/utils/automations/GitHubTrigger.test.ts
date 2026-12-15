import { describe, expect, it } from 'vitest'
import { gitHubSettingsOf } from '@/utils/automations/GitHubTrigger'

describe('gitHubSettingsOf', () => {
  it('reads the repo and what it is on, and nothing from a file written by hand that names neither', () => {
    expect(gitHubSettingsOf({ repo: 'o/r', on: 'issue' })).toEqual({ repo: 'o/r', on: 'issue' })
    for (const config of [{ repo: 3, on: true }, 'o/r', null, undefined]) expect(gitHubSettingsOf(config)).toEqual({ repo: '', on: '' })
  })
})
