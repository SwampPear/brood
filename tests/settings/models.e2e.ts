import { stat } from 'node:fs/promises'
import { join } from 'node:path'
import { expect } from 'e2e'
import { test } from '../fixtures/brood.ts'
import { type Fixtures, type Screen, seedProfiles, seedProject } from '../fixtures/helpers.ts'

async function openModels({ app, screen, daemon, sandbox }: Pick<Fixtures, 'app' | 'screen' | 'daemon' | 'sandbox'>) {
  await seedProfiles({ daemon, sandbox })
  await seedProject({ daemon, sandbox }, 'handbook', { 'one.md': 'x' })
  await app.open('/')
  await screen.getByRole('button', 'Profiles').click()
  await screen.getByRole('menuitem', 'Profile Settings').click()
  await screen.getByRole('tab', 'Models').click()
  await expect(screen.getByRole('listitem', 'Decision Model')).toBeVisible()
}

async function choose(screen: Screen, rowName: string, action: string) {
  await screen.getByRole('button', `Options for ${rowName}`).click()
  await screen.getByRole('menuitem', action).click()
}

test('both models start as Jev and Claude Sonnet on OpenRouter, with no key and nothing written', async ({ app, screen, daemon, sandbox, disk }) => {
  await openModels({ app, screen, daemon, sandbox })
  await expect(screen.getByRole('listitem', 'Decision Model')).toContainText('typesafe/jev-1.14')
  await expect(screen.getByRole('listitem', 'Reasoning Model')).toContainText('anthropic/claude-sonnet-5.5')
  await expect(screen.getByRole('listitem', 'Reasoning Model')).toContainText('OpenRouter · No key')
  await expect(screen.getByRole('list', 'Hosts').getByRole('listitem')).toHaveCount(3)
  expect(await disk.exists('userData/models.json')).toBe(false)
})

test('a key is saved for its owner alone, never shown again, and removed', async ({ app, screen, daemon, sandbox, disk }) => {
  await openModels({ app, screen, daemon, sandbox })
  const openrouter = screen.getByRole('listitem', 'OpenRouter')
  await choose(screen, 'OpenRouter', 'Set Key')
  const dialog = screen.getByRole('dialog', 'OpenRouter Key')
  await dialog.getByLabel('Key', { exact: true }).fill('sk-from-settings')
  await dialog.getByRole('button', 'Save').click()
  await expect(dialog).toBeHidden()
  await expect(openrouter).toContainText('Key saved')
  await expect(screen.getByRole('listitem', 'Decision Model')).not.toContainText('No key')
  expect(await disk.readJson('userData/models.json')).toMatchObject({ keys: { openrouter: 'sk-from-settings' } })
  expect((await stat(join(sandbox.userDataDir, 'models.json'))).mode & 0o777).toBe(0o600)

  await choose(screen, 'OpenRouter', 'Replace Key')
  await expect(dialog.getByRole('button', 'Save')).toBeDisabled() // As the saved key is not filled in.
  await dialog.getByRole('button', 'Close').click()

  await choose(screen, 'OpenRouter', 'Remove Key')
  await expect(openrouter).toContainText('No key')
  expect(await disk.read('userData/models.json')).not.toContain('sk-from-settings')
})

test("a host chosen for one model fills in its model and leaves the other's alone", async ({ app, screen, daemon, sandbox, disk }) => {
  await openModels({ app, screen, daemon, sandbox })
  await choose(screen, 'Reasoning Model', 'Edit Model')
  const dialog = screen.getByRole('dialog', 'Edit Reasoning Model')
  await dialog.getByRole('button', 'Host').click()
  await screen.getByRole('menuitemradio', 'Vercel AI Gateway').click()
  await expect(dialog.getByRole('textbox', 'Model')).toHaveValue('anthropic/claude-opus-5')
  await dialog.getByRole('button', 'Save').click()
  await expect(dialog).toBeHidden()
  await expect(screen.getByRole('listitem', 'Reasoning Model')).toContainText('anthropic/claude-opus-5')
  expect(await disk.readJson('userData/models.json')).toEqual({
    decision: { host: 'openrouter', model: 'typesafe/jev-1.14' },
    reasoning: { host: 'gateway', model: 'anthropic/claude-opus-5' },
  })
})

test('a base URL that would send a key in the clear is refused with why', async ({ app, screen, daemon, sandbox, disk }) => {
  await openModels({ app, screen, daemon, sandbox })
  await choose(screen, 'Other', 'Set Base URL')
  const dialog = screen.getByRole('dialog', 'Other Host')
  await dialog.getByRole('textbox', 'Base URL').fill('http://proxy.example.com/v1')
  await dialog.getByRole('button', 'Save').click()
  await expect(dialog.getByRole('alert')).toContainText('must start with https://')
  expect(await disk.exists('userData/models.json')).toBe(false)
  await dialog.getByRole('textbox', 'Base URL').fill('https://proxy.example.com/v1')
  await dialog.getByRole('button', 'Save').click()
  await expect(dialog).toBeHidden()
  await expect(screen.getByRole('listitem', 'Other')).toContainText('https://proxy.example.com/v1')
  expect(await disk.readJson('userData/models.json')).toMatchObject({ customBaseUrl: 'https://proxy.example.com/v1' })
})
