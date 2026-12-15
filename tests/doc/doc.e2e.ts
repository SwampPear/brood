import { expect } from 'e2e'
import { readFile, writeFile } from 'node:fs/promises'
import { join } from 'node:path'
import { test } from '../fixtures/brood.ts'
import { row, seedProject } from '../fixtures/helpers.ts'

const PNG = Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNkYPhfDwAChwGA60e6kgAAAABJRU5ErkJggg==', 'base64')

test('opening a note shows its text in the editor', async ({ app, screen, daemon, sandbox }) => {
  await seedProject({ daemon, sandbox }, 'handbook', { 'one.md': 'hello from disk' })
  await app.open('/')
  await row(screen, 'one').click()
  await expect(screen.getByText('hello from disk')).toBeVisible()
})

test('typing is saved to the file after a pause', async ({ app, screen, daemon, sandbox }) => {
  const folder = await seedProject({ daemon, sandbox }, 'handbook', { 'one.md': 'start' })
  await app.open('/')
  await row(screen, 'one').click()
  await expect(screen.getByText('start')).toBeVisible()
  await screen.getByText('start').click()
  await screen.getByRole('textbox', 'Editor content').press('End')
  for (const key of [' ', 'a', 'n', 'd']) await screen.getByRole('textbox', 'Editor content').press(key === ' ' ? 'Space' : key)
  await expect.poll(() => readFile(join(folder, 'one.md'), 'utf8')).toBe('start and')
})

test('a file rewritten on disk appears without a click', async ({ app, screen, daemon, sandbox }) => {
  const folder = await seedProject({ daemon, sandbox }, 'handbook', { 'one.md': 'before' })
  await app.open('/')
  await row(screen, 'one').click()
  await expect(screen.getByText('before')).toBeVisible()
  await writeFile(join(folder, 'one.md'), 'after an agent wrote')
  await expect(screen.getByText('after an agent wrote')).toBeVisible()
})

test('an image opens as an image', async ({ app, screen, daemon, sandbox }) => {
  const folder = await seedProject({ daemon, sandbox }, 'handbook', { 'one.md': 'x' })
  await writeFile(join(folder, 'dot.png'), PNG)
  await app.open('/')
  await row(screen, 'dot.png').click()
  await expect(screen.getByRole('img', 'dot.png')).toBeVisible()
})

test('a file that is not text says so and shows no editor', async ({ app, screen, daemon, sandbox }) => {
  const folder = await seedProject({ daemon, sandbox }, 'handbook', { 'one.md': 'x' })
  await writeFile(join(folder, 'blob.bin'), Buffer.from([0xff, 0xfe, 0x00]))
  await app.open('/')
  await row(screen, 'blob.bin').click()
  await expect(screen.getByRole('alert').first()).toHaveText('blob.bin is not text.')
  await expect(screen.getByRole('textbox', 'Editor content')).toHaveCount(0)
})
