import { describe, expect, it } from 'vitest'
import type { TreeEntry, TreeRoot } from '@/types/Tree'
import { AGENT_FILES } from '@/utils/agents/Agents'
import { AUTOMATION_FILES } from '@/utils/automations/Automations'
import { namedFileOf, namedPathOf, namedTreeOf, untitledName, withoutNamed } from '@/utils/explorer/NamedFiles'

describe('namedFileOf', () => {
  it('names a markdown file directly in the project’s agents folder, and no other', () => {
    expect(namedFileOf(AGENT_FILES, 'project', 'agents/tidy up.md')).toBe('tidy up')
    for (const path of ['tidy.md', 'agents/deep/tidy.md', 'agents/tidy.txt', 'agents/.hidden.md', 'notes/agents/tidy.md'])
      expect(namedFileOf(AGENT_FILES, 'project', path)).toBeNull()
    expect(namedFileOf(AGENT_FILES, 'repo:site', 'agents/tidy.md')).toBeNull()
  })
})

describe('namedPathOf', () => {
  it('refuses a name no file directly in the folder can have', () => {
    expect(namedPathOf(AGENT_FILES, 'tidy up')).toBe('agents/tidy up.md')
    for (const name of ['a/b', 'a\\b', 'a:b', '.hidden']) expect(() => namedPathOf(AGENT_FILES, name)).toThrow('cannot name an agent')
  })
})

describe('untitledName', () => {
  it('counts past the names taken, whatever their case', () => {
    expect(untitledName([])).toBe('Untitled')
    expect(untitledName(['untitled', 'Untitled 2'])).toBe('Untitled 3')
  })
})

describe('the agents apart from the files', () => {
  const file = (path: string): TreeEntry => ({ kind: 'file', path, name: path.split('/').at(-1)! })
  const treeWith = (...children: TreeEntry[]): TreeRoot => ({
    root: 'project',
    label: 'handbook',
    branch: null,
    entries: [{ kind: 'dir', path: 'agents', name: 'agents', children }, file('plan.md')],
  })

  it('are a tree of their own, and their folder is left out of the files', () => {
    const tree = treeWith(file('agents/tidy.md'))
    expect(namedTreeOf(AGENT_FILES, [tree]).entries).toEqual([file('agents/tidy.md')])
    expect(withoutNamed(AGENT_FILES, tree).entries).toEqual([file('plan.md')])
  })

  it('leave the folder among the files while it holds anything else', () => {
    const left = withoutNamed(AGENT_FILES, treeWith(file('agents/tidy.md'), file('agents/notes.txt'))).entries[0]
    expect(left.children).toEqual([file('agents/notes.txt')])
  })

  it('are only the project’s, so a repo’s folder of that name stays', () => {
    const repo = { ...treeWith(file('agents/tidy.md')), root: 'repo:site' }
    expect(namedTreeOf(AGENT_FILES, [repo]).entries).toEqual([])
    expect(withoutNamed(AGENT_FILES, repo)).toBe(repo)
  })
})

describe('an automation', () => {
  it('is named for its file in a folder of its own', () => {
    expect(namedFileOf(AUTOMATION_FILES, 'project', 'automations/PR Review.md')).toBe('PR Review')
    expect(namedFileOf(AUTOMATION_FILES, 'project', 'agents/PR Review.md')).toBeNull()
    expect(() => namedPathOf(AUTOMATION_FILES, 'a/b')).toThrow('cannot name an automation')
  })
})
