import { describe, expect, it } from 'vitest'
import type { TreeEntry, TreeRoot } from '@/types/Tree'
import { AGENT_FILES } from '@/utils/agents/Agents'
import { AUTOMATION_FILES } from '@/utils/automations/Automations'
import { entriesAt, namedFileOf, namedPathOf, namedTreeOf, untitledName, withoutNamed } from '@/utils/explorer/NamedFiles'

describe('namedFileOf', () => {
  it('names a markdown file in the project’s agents folder or a folder in it for its path there, and no other', () => {
    expect(namedFileOf(AGENT_FILES, 'project', 'agents/tidy up.md')).toBe('tidy up')
    expect(namedFileOf(AGENT_FILES, 'project', 'agents/ops/nightly/tidy.md')).toBe('ops/nightly/tidy')
    for (const path of ['tidy.md', 'agents/tidy.txt', 'agents/.hidden.md', 'agents/.ops/tidy.md', 'notes/agents/tidy.md'])
      expect(namedFileOf(AGENT_FILES, 'project', path)).toBeNull()
    expect(namedFileOf(AGENT_FILES, 'repo:site', 'agents/tidy.md')).toBeNull()
  })
})

describe('namedPathOf', () => {
  it('puts a name with a slash in a folder, and refuses one no file there can have', () => {
    expect(namedPathOf(AGENT_FILES, 'tidy up')).toBe('agents/tidy up.md')
    expect(namedPathOf(AGENT_FILES, 'ops/tidy')).toBe('agents/ops/tidy.md')
    for (const name of ['a\\b', 'a:b', '.hidden', 'ops/.hidden', 'ops//tidy', '/tidy', 'ops/'])
      expect(() => namedPathOf(AGENT_FILES, name)).toThrow('cannot name an agent')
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

  it('keep their folders, an empty one too, and leave a folder among the files only for what else it holds', () => {
    const ops = { kind: 'dir' as const, path: 'agents/ops', name: 'ops', children: [file('agents/ops/sweep.md'), file('agents/ops/notes.txt')] }
    const empty = { kind: 'dir' as const, path: 'agents/empty', name: 'empty', children: [] }
    const tree = treeWith(file('agents/tidy.md'), ops, empty)
    const named = namedTreeOf(AGENT_FILES, [tree])
    expect(named.entries).toEqual([file('agents/tidy.md'), { ...ops, children: [file('agents/ops/sweep.md')] }, empty])
    expect(withoutNamed(AGENT_FILES, tree).entries[0].children).toEqual([{ ...ops, children: [file('agents/ops/notes.txt')] }])
    expect(entriesAt(named, 'agents/ops')).toEqual([file('agents/ops/sweep.md')])
    expect(entriesAt(named, 'agents')).toBe(named.entries)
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
    expect(() => namedPathOf(AUTOMATION_FILES, 'a:b')).toThrow('cannot name an automation')
  })
})
