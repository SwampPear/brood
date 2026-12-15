import { stat } from 'node:fs/promises'
import { join } from 'node:path'
import { expect } from 'e2e'
import { test } from '../fixtures/brood.ts'
import { type Fixtures, seedProfiles, seedProject } from '../fixtures/helpers.ts'

async function openModels({ app, screen, daemon, sandbox }: Pick<Fixtures, 'app' | 'screen' | 'daemon' | 'sandbox'>) {
  await seedProfiles({ daemon, sandbox })
  await seedProject({ daemon, sandbox }, 'handbook', { 'one.md': 'x' })
  await app.open('/')
  await screen.getByRole('button', 'Profiles').click()
  await screen.getByRole('menuitem', 'Profile Settings').click()
  const models = screen.getByRole('form', 'Models')
  await expect(models.getByRole('group', 'Decision Model')).toBeVisible()
  return models
}

test('both models start as Jev and Claude Sonnet on OpenRouter, with nothing to save', async ({ app, screen, daemon, sandbox, disk }) => {
  const models = await openModels({ app, screen, daemon, sandbox })
  await expect(models.getByRole('group', 'Decision Model').getByLabel('Model', { exact: true })).toHaveValue('typesafe/jev-1.14')
  await expect(models.getByRole('group', 'Reasoning Model').getByLabel('Model', { exact: true })).toHaveValue('anthropic/claude-sonnet-5.5')
  await expect(models.getByRole('button', 'Host')).toHaveCount(2)
  await expect(models.getByRole('button', 'Save Models')).toBeDisabled()
  expect(await disk.exists('userData/models.json')).toBe(false)
})

test('a key is saved for its owner alone, never shown again, and removed', async ({ app, screen, daemon, sandbox, disk }) => {
  const models = await openModels({ app, screen, daemon, sandbox })
  await models.getByLabel('OpenRouter key', { exact: true }).fill('sk-from-settings')
  await models.getByRole('button', 'Save Models').click()
  await expect(models.getByRole('button', 'Remove OpenRouter key')).toBeVisible()
  await expect(models.getByRole('button', 'Save Models')).toBeDisabled() // As nothing typed is left.
  expect(await disk.readJson('userData/models.json')).toMatchObject({ keys: { openrouter: 'sk-from-settings' } })
  expect((await stat(join(sandbox.userDataDir, 'models.json'))).mode & 0o777).toBe(0o600)

  await models.getByRole('button', 'Remove OpenRouter key').click()
  await expect(models.getByRole('button', 'Remove OpenRouter key')).toHaveCount(0)
  expect(await disk.read('userData/models.json')).not.toContain('sk-from-settings')
})

test("a host chosen for one model fills in its model and leaves the other's alone", async ({ app, screen, daemon, sandbox, disk }) => {
  const models = await openModels({ app, screen, daemon, sandbox })
  const reasoning = models.getByRole('group', 'Reasoning Model')
  await reasoning.getByRole('button', 'Host').click()
  await screen.getByRole('menuitemradio', 'Vercel AI Gateway').click()
  await expect(reasoning.getByLabel('Model', { exact: true })).toHaveValue('anthropic/claude-opus-5')
  await models.getByRole('button', 'Save Models').click()
  await expect(models.getByRole('button', 'Save Models')).toBeDisabled()
  expect(await disk.readJson('userData/models.json')).toEqual({
    decision: { host: 'openrouter', model: 'typesafe/jev-1.14' },
    reasoning: { host: 'gateway', model: 'anthropic/claude-opus-5' },
  })
})

test('a base URL that would send a key in the clear is refused with why', async ({ app, screen, daemon, sandbox, disk }) => {
  const models = await openModels({ app, screen, daemon, sandbox })
  await models.getByLabel('Other base URL').fill('http://proxy.example.com/v1')
  await models.getByRole('button', 'Save Models').click()
  await expect(models.getByRole('alert')).toContainText('must start with https://')
  expect(await disk.exists('userData/models.json')).toBe(false)
  await models.getByLabel('Other base URL').fill('https://proxy.example.com/v1')
  await models.getByRole('button', 'Save Models').click()
  await expect(models.getByRole('button', 'Save Models')).toBeDisabled()
  expect(await disk.readJson('userData/models.json')).toMatchObject({ customBaseUrl: 'https://proxy.example.com/v1' })
})
