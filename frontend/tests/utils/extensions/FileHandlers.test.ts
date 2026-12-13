import { describe, expect, it } from 'vitest'
import type { Extension } from '@/types/Extension'
import { fileHandlingOf } from '@/utils/extensions/FileHandlers'

const handlerOf = (source: Extension['source'], name: string, extensions: string[], error?: string): Extension => ({
  source,
  name,
  title: name,
  permissions: ['file'],
  views: [],
  files: [{ extensions, entry: 'index.html', icon: 'notebook' }],
  baseUrl: `/extensions/${source}/${name}/`,
  error,
})

describe('file handlers', () => {
  it('finds the extension that claims a kind of file, whatever case the name is in', () => {
    const jupyter = handlerOf('builtin', 'jupyter', ['ipynb'])
    expect(fileHandlingOf([jupyter], 'docs/Analysis.IPYNB')).toEqual({ extension: jupyter, handler: jupyter.files?.[0] })
    expect(fileHandlingOf([jupyter], 'docs/analysis.md')).toBeNull()
    expect(fileHandlingOf([jupyter], 'ipynb')).toBeNull()
  })

  it("gives a kind of file to the project's extension over the user's, and the user's over brood's own", () => {
    const listed = [handlerOf('builtin', 'jupyter', ['ipynb']), handlerOf('user', 'mine', ['ipynb']), handlerOf('project', 'theirs', ['ipynb'])]
    expect(fileHandlingOf(listed, 'a.ipynb')?.extension.name).toBe('theirs')
    expect(fileHandlingOf(listed.slice(0, 2), 'a.ipynb')?.extension.name).toBe('mine')
  })

  it('passes over an extension listed with an error, and one with no handlers', () => {
    const jupyter = handlerOf('builtin', 'jupyter', ['ipynb'])
    const broken = handlerOf('project', 'broken', ['ipynb'], 'brood.json is not JSON that parses.')
    const plain: Extension = { ...handlerOf('project', 'plain', []), files: undefined }
    expect(fileHandlingOf([jupyter, broken, plain], 'a.ipynb')?.extension.name).toBe('jupyter')
  })
})
