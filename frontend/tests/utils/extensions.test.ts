import { describe, expect, it, vi } from 'vitest'
import type { Extension } from '@/types/Extension'
import { answerOf, requestOf, type ExtensionHost } from '@/utils/extensions/ExtensionMethods'
import { fileHandlingOf } from '@/utils/extensions/FileHandlers'
import { postJson } from '@/utils/core/Api'
import { SAND } from '@/utils/profile/Themes'

vi.mock('@/utils/core/Api', () => ({ postJson: vi.fn() }))

const charts: Extension = {
  name: 'charts',
  files: [{ extensions: ['chart'], entry: 'index.html' }],
  settings: [{ id: 'grid', default: true }],
}

const hostOf = (write = vi.fn()): ExtensionHost => ({
  extension: charts,
  theme: SAND,
  file: { root: 'project', path: 'a.chart', read: () => 'text', write },
})

describe('fileHandlingOf', () => {
  it('finds the extension that shows a file, whatever the case of its name', () => {
    expect(fileHandlingOf([charts], 'plans/Flow.CHART')).toEqual({ extension: charts, handler: charts.files[0] })
  })

  it('leaves every other file to the editor', () => {
    expect(fileHandlingOf([charts], 'chart')).toBeNull()
    expect(fileHandlingOf([charts], 'a.md')).toBeNull()
  })
})

describe('answerOf', () => {
  const ask = (method: string, params: unknown[] = [], host = hostOf()) => answerOf(host, { id: 7, method, params })

  it('answers the theme, the settings and the file', async () => {
    expect(await ask('context')).toEqual({ id: 7, result: { theme: 'light', colors: SAND.colors } })
    expect(await ask('settings.read')).toEqual({ id: 7, result: { grid: true } })
    expect(await ask('file.read')).toEqual({ id: 7, result: { root: 'project', path: 'a.chart', text: 'text' } })
  })

  it('hands back what the page writes, and refuses what is not text', async () => {
    const write = vi.fn()
    await ask('file.write', ['next'], hostOf(write))
    expect(write).toHaveBeenCalledExactlyOnceWith('next')
    expect(await ask('file.write', [3], hostOf(write))).toEqual({ id: 7, error: 'file.write takes the text as a string, not 3.' })
    expect(write).toHaveBeenCalledOnce()
  })

  it('asks the models through the daemon, and hands back why it would not', async () => {
    vi.mocked(postJson).mockResolvedValueOnce({ value: 4 }).mockRejectedValueOnce(new Error('It needs a key.'))
    expect(await ask('generate', [{ instructions: 'Four.' }])).toEqual({ id: 7, result: { value: 4 } })
    expect(postJson).toHaveBeenLastCalledWith('/api/generate', { instructions: 'Four.' })
    expect(await ask('decide')).toEqual({ id: 7, error: 'It needs a key.' })
    expect(postJson).toHaveBeenLastCalledWith('/api/decide', null)
  })

  it('refuses a method brood does not have', async () => {
    expect(await ask('toString')).toEqual({ id: 7, error: 'brood has no method toString.' })
  })
})

describe('requestOf', () => {
  it('takes only a message of the SDK', () => {
    expect(requestOf({ brood: 1, id: 1, method: 'context', params: [] })).toEqual({ id: 1, method: 'context', params: [] })
    for (const other of [null, 'x', { id: 1, method: 'context', params: [] }, { brood: 1, id: '1', method: 'context', params: [] }])
      expect(requestOf(other)).toBeNull()
  })
})
