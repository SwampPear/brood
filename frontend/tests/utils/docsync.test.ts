import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { DocSync } from '@/utils/doc/DocSync'

function setup(disk = 'disk') {
  const state = {
    disk,
    writes: [] as string[],
    texts: [] as string[],
    failures: [] as (string | null)[],
    refuse: false,
    gate: null as null | Promise<void>,
  }
  const sync = new DocSync({
    read: async () => state.disk,
    write: async (text) => {
      await state.gate
      if (state.refuse) throw new Error('refused')
      state.writes.push(text)
      state.disk = text
    },
    onText: (text) => state.texts.push(text),
    onFailure: (message) => state.failures.push(message),
    delayMs: 500,
  })
  return { state, sync }
}

describe('DocSync', () => {
  beforeEach(() => vi.useFakeTimers())
  afterEach(() => vi.useRealTimers())

  it('flushes what waits behind a write under way, and fails when it is refused', async () => {
    const { state, sync } = setup()
    let open = () => {}
    state.gate = new Promise((resolve) => (open = resolve))
    sync.change('a')
    sync.save()
    sync.change('ab')
    const flushed = sync.flush()
    open()
    await flushed
    expect(state.writes).toEqual(['a', 'ab'])
    state.refuse = true
    sync.change('abc')
    await expect(sync.flush()).rejects.toThrow('could not be saved')
  })

  it('writes once, a pause after typing stops, with the latest text', async () => {
    const { state, sync } = setup()
    sync.change('a')
    await vi.advanceTimersByTimeAsync(300)
    sync.change('ab')
    await vi.advanceTimersByTimeAsync(300)
    expect(state.writes).toEqual([])
    await vi.advanceTimersByTimeAsync(300)
    expect(state.writes).toEqual(['ab'])
  })

  it('reads the file on follow and hands the text over', async () => {
    const { state, sync } = setup('hello')
    sync.follow()
    await vi.advanceTimersByTimeAsync(0)
    expect(state.texts).toEqual(['hello'])
  })

  it('never reads over typing that is not yet on disk', async () => {
    const { state, sync } = setup('old')
    sync.change('typed')
    sync.follow()
    await vi.advanceTimersByTimeAsync(0)
    expect(state.texts).toEqual([])
  })

  it('drops a read that typing overtook', async () => {
    const { state, sync } = setup('old')
    sync.follow()
    sync.change('typed')
    await vi.advanceTimersByTimeAsync(0)
    expect(state.texts).toEqual([])
  })

  it('keeps the text of a refused write, reports it and writes it again on follow', async () => {
    const { state, sync } = setup()
    state.refuse = true
    sync.change('a')
    await vi.advanceTimersByTimeAsync(600)
    expect(state.failures).toEqual(['refused'])
    state.refuse = false
    sync.follow()
    await vi.advanceTimersByTimeAsync(0)
    expect(state.writes).toEqual(['a'])
    expect(state.failures.at(-1)).toBeNull()
  })

  it('has one write in flight, and sends typing that arrived meanwhile after it', async () => {
    const { state, sync } = setup()
    let open = () => {}
    state.gate = new Promise<void>((resolve) => (open = resolve))
    sync.change('a')
    await vi.advanceTimersByTimeAsync(600)
    sync.change('ab')
    await vi.advanceTimersByTimeAsync(600)
    expect(state.writes).toEqual([])
    open()
    await vi.advanceTimersByTimeAsync(0)
    expect(state.writes).toEqual(['a', 'ab'])
  })

  it('writes what waits when it ends, and then says nothing more', async () => {
    const { state, sync } = setup()
    sync.change('last')
    sync.end()
    await vi.advanceTimersByTimeAsync(0)
    expect(state.writes).toEqual(['last'])
    expect(state.failures).toEqual([])
    sync.follow()
    await vi.advanceTimersByTimeAsync(0)
    expect(state.texts).toEqual([])
  })
})
