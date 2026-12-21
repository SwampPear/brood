import { expect } from 'e2e'
import { writeFile } from 'node:fs/promises'
import { join } from 'node:path'
import { test } from '../fixtures/brood.ts'
import { seedProject } from '../fixtures/helpers.ts'

// Reads the feed until a frame says what it was waited for.
async function listen(apiUrl: string, until: (frame: string) => boolean) {
  const response = await fetch(`${apiUrl}/api/events`, { headers: { accept: 'text/event-stream' } })
  const reader = response.body!.getReader()
  const decoder = new TextDecoder()
  return {
    heard: async () => {
      let text = ''
      const deadline = Date.now() + 10_000
      while (Date.now() < deadline) {
        const { value, done } = await reader.read()
        if (done) break
        text += decoder.decode(value)
        if (until(text)) return text
      }
      throw new Error(`the feed never said it; it said ${JSON.stringify(text)}`)
    },
    stop: () => reader.cancel(),
  }
}

test('a change on disk is told as a tree event for its root', async ({ daemon, sandbox }) => {
  const folder = await seedProject({ daemon, sandbox }, 'handbook', { '.repos/site/a.rs': 'x' })
  await new Promise((resolve) => setTimeout(resolve, 800))
  const feed = await listen(daemon.apiUrl, (text) => text.includes('"root":"repo:site"'))
  await writeFile(join(folder, '.repos/site/b.rs'), 'x')
  expect(await feed.heard()).toContain('data: {"type":"tree","root":"repo:site"}')
  await feed.stop()
})

test('opening a project tells the pages to read everything', async ({ daemon, sandbox }) => {
  const feed = await listen(daemon.apiUrl, (text) => text.includes('resync'))
  await seedProject({ daemon, sandbox }, 'handbook')
  expect(await feed.heard()).toContain('data: {"type":"resync"}')
  await feed.stop()
})

test('the daemon follows the project it had open when it started', async ({ daemon, sandbox }) => {
  const folder = await seedProject({ daemon, sandbox }, 'handbook', { 'a.md': 'x' })
  await daemon.restart()
  await new Promise((resolve) => setTimeout(resolve, 800))
  const feed = await listen(daemon.apiUrl, (text) => text.includes('"root":"project"'))
  await writeFile(join(folder, 'b.md'), 'x')
  expect(await feed.heard()).toContain('"type":"tree","root":"project"')
  await feed.stop()
})

test('the daemon stops promptly while a page is listening', async ({ daemon }) => {
  const response = await fetch(`${daemon.apiUrl}/api/events`)
  const reading = response.body!.getReader().read()
  const started = Date.now()
  await daemon.restart()
  expect(Date.now() - started).toBeLessThan(3_000)
  expect((await reading).done).toBe(true)
})
