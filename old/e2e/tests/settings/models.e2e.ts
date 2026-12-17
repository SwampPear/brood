import { stat } from 'node:fs/promises'
import { join } from 'node:path'
import { expect } from 'e2e'
import { test } from '../../fixtures/brood.ts'
import type { Fixtures } from '../../fixtures/helpers.ts'

test.beforeEach(async ({ api }) => {
  await api.createProfile()
})

const rowOf = (screen: Fixtures['screen'], card: string, name: string) =>
  screen.getByRole('tabpanel', 'Models').getByRole('list', card).getByRole('listitem').filter({ hasText: name })

test('both models start as Jev and Claude Sonnet on OpenRouter, with no key', async ({ app, screen }) => {
  await app.open('/settings?section=models')
  await expect(rowOf(screen, 'Models', 'Decision Model')).toContainText('typesafe/jev-1.14')
  await expect(rowOf(screen, 'Models', 'Decision Model')).toContainText('OpenRouter · No key')
  await expect(rowOf(screen, 'Models', 'Reasoning Model')).toContainText('anthropic/claude-sonnet-5.5')
  await expect(rowOf(screen, 'Hosts', 'Vercel AI Gateway')).toContainText('No key')
})

test("a host's key is set in Settings, kept on disk by its owner alone, and removed", async ({ app, screen, disk, sandbox }) => {
  await app.open('/settings?section=models')
  const openRouter = rowOf(screen, 'Hosts', 'OpenRouter')
  await openRouter.getByRole('button', 'Options for OpenRouter').click()
  await screen.getByRole('menuitem', 'Set Key').click()
  const dialog = screen.getByRole('dialog', 'OpenRouter Key')
  await dialog.getByLabel('API Key').fill('sk-from-settings')
  await dialog.getByRole('button', 'Save').click()

  await expect(openRouter).toContainText('Key saved')
  await expect(rowOf(screen, 'Models', 'Decision Model')).not.toContainText('No key')
  expect(await disk.readJson('userData/models.json')).toMatchObject({ keys: { openrouter: 'sk-from-settings' } })
  expect((await stat(join(sandbox.root, 'userData', 'models.json'))).mode & 0o777).toBe(0o600)

  await openRouter.getByRole('button', 'Options for OpenRouter').click()
  await screen.getByRole('menuitem', 'Remove Key').click()
  await expect(openRouter).toContainText('No key')
  expect(await disk.readJson('userData/models.json')).not.toHaveProperty('keys.openrouter')
})

test("choosing the Vercel AI Gateway for the reasoning model fills in its model and leaves the decision model's alone", async ({
  app,
  screen,
  disk,
}) => {
  await app.open('/settings?section=models')
  await rowOf(screen, 'Models', 'Reasoning Model').getByRole('button', 'Options for Reasoning Model').click()
  await screen.getByRole('menuitem', 'Edit Reasoning Model').click()
  const dialog = screen.getByRole('dialog', 'Edit Reasoning Model')
  await dialog.getByRole('button', 'Host').click()
  await screen.getByRole('menuitemradio', 'Vercel AI Gateway').click()
  await expect(dialog.getByLabel('Model')).toHaveValue('anthropic/claude-opus-5')
  await dialog.getByRole('button', 'Save').click()

  await expect(rowOf(screen, 'Models', 'Reasoning Model')).toContainText('Vercel AI Gateway · No key')
  expect(await disk.readJson('userData/models.json')).toMatchObject({
    decision: { host: 'openrouter', model: 'typesafe/jev-1.14' },
    reasoning: { host: 'gateway', model: 'anthropic/claude-opus-5' },
  })
})
