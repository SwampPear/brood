import { describe, expect, it, vi } from 'vitest'
import { addTriggerActions } from '@/components/automations/TriggerActions'

const gitHub = (account: string) => ({ id: 'github', title: 'GitHub', account })

describe('addTriggerActions', () => {
  it('offers GitHub only once it is connected', () => {
    expect(addTriggerActions([gitHub('')], vi.fn()).map((entry) => entry.id)).toEqual(['every', 'manual'])
    expect(addTriggerActions([gitHub('tester')], vi.fn()).map((entry) => entry.label)).toEqual(['Schedule', 'Manual', 'GitHub'])
  })

  it('adds a GitHub trigger on a new pull request or a new issue, its repo left to be written', () => {
    const add = vi.fn()
    const gitHubEntry = addTriggerActions([gitHub('tester')], add).at(-1)!
    const triggers = 'sections' in gitHubEntry ? gitHubEntry.sections.flatMap((section) => section.actions) : []
    expect(triggers.map((trigger) => trigger.label)).toEqual(['New Pull Request', 'New Issue'])
    for (const trigger of triggers) if ('onSelect' in trigger) trigger.onSelect()
    expect(add.mock.calls).toEqual([
      [{ kind: 'github', config: { repo: '', on: 'pull_request' } }],
      [{ kind: 'github', config: { repo: '', on: 'issue' } }],
    ])
  })
})
