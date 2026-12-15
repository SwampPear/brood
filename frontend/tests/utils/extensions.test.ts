import { describe, expect, it, vi } from 'vitest'
import type { Extension } from '@/types/Extension'
import { answerOf, requestOf, type ExtensionHost } from '@/utils/extensions/ExtensionMethods'
import { fileHandlingOf } from '@/utils/extensions/FileHandlers'
import { SAND } from '@/utils/profile/Themes'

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

  it('answers the theme, the settings and the file', () => {
    expect(ask('context')).toEqual({ id: 7, result: { theme: 'light', colors: SAND.colors } })
    expect(ask('settings.read')).toEqual({ id: 7, result: { grid: true } })
    expect(ask('file.read')).toEqual({ id: 7, result: { root: 'project', path: 'a.chart', text: 'text' } })
  })

  it('hands back what the page writes, and refuses what is not text', () => {
    const write = vi.fn()
    ask('file.write', ['next'], hostOf(write))
    expect(write).toHaveBeenCalledExactlyOnceWith('next')
    expect(ask('file.write', [3], hostOf(write))).toEqual({ id: 7, error: 'file.write takes the text as a string, not 3.' })
    expect(write).toHaveBeenCalledOnce()
  })

  it('refuses a method brood does not have', () => {
    expect(ask('toString')).toEqual({ id: 7, error: 'brood has no method toString.' })
  })
})

describe('requestOf', () => {
  it('takes only a message of the SDK', () => {
    expect(requestOf({ brood: 1, id: 1, method: 'context', params: [] })).toEqual({ id: 1, method: 'context', params: [] })
    for (const other of [null, 'x', { id: 1, method: 'context', params: [] }, { brood: 1, id: '1', method: 'context', params: [] }])
      expect(requestOf(other)).toBeNull()
  })
})
