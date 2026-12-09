import { mkdir, writeFile } from 'node:fs/promises'
import { join } from 'node:path'
import { expect } from 'e2e'
import { test } from '../fixtures/brood.ts'

type Fixtures = Parameters<Parameters<typeof test>[1]>[0]

interface SavedMother {
  agent: string
  passphraseHash: string
  passphraseSalt: string
}

interface SavedProfile {
  name: string
  nudges: Record<string, boolean>
  mother: SavedMother | null
}

const savedProfile = async (disk: Fixtures['disk']) =>
  (await disk.readJson<{ profiles: SavedProfile[] }>('userData/config.json')).profiles.find((profile) => profile.name === 'tester')

// Mother set up from settings, answering the passphrase shown once.
async function setUpMother(app: Fixtures['app'], screen: Fixtures['screen'], browser: Fixtures['browser']) {
  await app.open('/settings?section=mother')
  await screen.getByRole('button', 'Set Up Mother').click()
  const shown = screen.getByRole('dialog', "Mother's Passphrase")
  await expect(shown).toBeVisible()
  const passphrase = await browser.evaluate(() => document.querySelector<HTMLInputElement>('[role="dialog"] input[readonly]')?.value ?? '')
  await shown.getByRole('button', 'Done').click()
  return passphrase
}

async function openMother(app: Fixtures['app'], screen: Fixtures['screen']) {
  await app.open('/')
  await screen.getByRole('button', 'New tab').click()
  await screen.getByRole('menuitem', 'Mother').click()
}

test.beforeEach(async ({ api }) => {
  await api.createProfile('tester')
  await api.createProject('p')
})

test('mother set up in settings keeps only a hash of the passphrase it shows once', async ({ app, screen, browser, disk }) => {
  const passphrase = await setUpMother(app, screen, browser)
  expect(passphrase).toMatch(/^([0-9a-f]{4}-){7}[0-9a-f]{4}$/)

  const saved = await disk.read('userData/config.json')
  expect(saved).not.toContain(passphrase)
  const mother = (await savedProfile(disk)).mother as SavedMother
  expect(mother.agent).toBe('claude')
  expect(mother.passphraseHash).toMatch(/^[0-9a-f]{64}$/)
  await expect(screen.getByText('Brood holds the passphrase until it stops, and hands it to mother alone.')).toBeVisible()
})

test('mother opens from the new tab menu once, and choosing it again goes to its tab', async ({ app, screen, browser }) => {
  await setUpMother(app, screen, browser)
  await openMother(app, screen)
  await expect(screen.getByRole('tab', 'Mother')).toHaveCount(1)
  await expect(screen.getByRole('tab', 'Mother')).toHaveAttribute('aria-selected', 'true')

  await screen.getByRole('button', 'New tab').click()
  await screen.getByRole('menuitem', 'Terminal').click()
  await expect(screen.getByRole('tab', 'Mother')).toHaveAttribute('aria-selected', 'false')
  await screen.getByRole('button', 'New tab').click()
  await screen.getByRole('menuitem', 'Mother').click()
  await expect(screen.getByRole('tab', 'Mother')).toHaveCount(1)
  await expect(screen.getByRole('tab', 'Mother')).toHaveAttribute('aria-selected', 'true')
})

test('choosing mother before it is set up goes to its settings', async ({ app, screen, browser }) => {
  await openMother(app, screen)
  await expect(browser).toHaveURL('/settings?section=mother')
  await expect(screen.getByRole('button', 'Set Up Mother')).toBeVisible()
})

test("a dispute waiting on a ruling shows on mother's tab", async ({ app, screen, browser, sandbox }) => {
  await setUpMother(app, screen, browser)
  await openMother(app, screen)
  const disputes = join(sandbox.projectsDir, 'p', 'a2a', 'disputes')
  await mkdir(disputes, { recursive: true })
  await writeFile(
    join(disputes, '2026-12-09-who-owns-sync.md'),
    '---\nid: 2026-12-09-who-owns-sync\nstate: open\nraised by: a1\nparties: a1, b2\nabout: notes/sync.md\nruled by:\n---\n\n# Who owns sync\n\n## Position: a1\n\nme\n',
  )
  await expect(screen.getByRole('tab', 'Mother').getByLabel('1 unsettled dispute')).toBeVisible()
})

test('the passphrase shown once copies with its button', async ({ app, screen, browser }) => {
  await app.open('/settings?section=mother')
  await screen.getByRole('button', 'Set Up Mother').click()
  const shown = screen.getByRole('dialog', "Mother's Passphrase")
  await browser.evaluate(() => {
    const copies: string[] = []
    Object.defineProperty(navigator, 'clipboard', {
      value: { writeText: async (text: string) => void copies.push(text) },
    })
    Object.assign(window, { copies })
  })
  await shown.getByRole('button', 'Copy Passphrase').click()
  await expect(shown.getByRole('button', 'Copied')).toBeVisible()
  const [copied, passphrase] = await browser.evaluate(() => [
    (window as unknown as { copies: string[] }).copies[0],
    document.querySelector<HTMLInputElement>('[role="dialog"] input[readonly]')?.value,
  ])
  expect(copied).toBe(passphrase)
  expect(copied).toMatch(/^([0-9a-f]{4}-){7}[0-9a-f]{4}$/)
})

test('after a restart mother is locked until its passphrase is given again', async ({ app, screen, browser, backend }) => {
  const passphrase = await setUpMother(app, screen, browser)
  await backend.restart()
  await openMother(app, screen)

  const prompt = screen.getByRole('dialog', 'Unlock Mother')
  await prompt.getByRole('textbox').fill('not the passphrase at all')
  await prompt.getByRole('button', 'Unlock').click()
  await expect(prompt.getByText("That is not mother's passphrase.")).toBeVisible()
  await prompt.getByRole('textbox').fill(passphrase)
  await prompt.getByRole('button', 'Unlock').click()
  await expect(prompt).toBeHidden()
  await expect(screen.getByRole('tab', 'Mother')).toHaveAttribute('aria-selected', 'true')
})

test('a mother tab left open across a restart asks for the passphrase and opens afresh', async ({ app, screen, browser, backend, api }) => {
  const passphrase = await setUpMother(app, screen, browser)
  await openMother(app, screen)
  await expect(screen.getByRole('tab', 'Mother')).toHaveCount(1)
  await backend.restart()
  await openMother(app, screen)
  await expect(screen.getByText(/Mother is locked/)).toBeVisible()

  const prompt = screen.getByRole('dialog', 'Unlock Mother')
  await prompt.getByRole('textbox').fill(passphrase)
  await prompt.getByRole('button', 'Unlock').click()
  await expect(prompt).toBeHidden()
  await expect(screen.getByRole('tab', 'Mother')).toHaveCount(1)
  await expect(screen.getByRole('tab', 'Mother')).toHaveAttribute('aria-selected', 'true')
  await expect(screen.getByText(/Mother is locked/)).toBeHidden()
  await expect.poll(() => api.request('DELETE', '/api/terminal?session=terminal%3A2')).toEqual({ closed: true })
})

test("an agent's nudges are off until switched on in settings, which keeps them on the profile", async ({ app, screen, disk }) => {
  await app.open('/settings?section=agents')
  await expect(screen.getByText('Default · Nudges on')).toBeHidden()
  await screen.getByRole('button', 'Options for Codex').click()
  await screen.getByRole('menuitem', 'Turn Nudges On').click()
  await expect(screen.getByText('Default · Nudges on')).toBeVisible()
  expect((await savedProfile(disk)).nudges).toEqual({ codex: true })

  await screen.getByRole('button', 'Options for Codex').click()
  await screen.getByRole('menuitem', 'Turn Nudges Off').click()
  await expect(screen.getByText('Default · Nudges on')).toBeHidden()
  expect((await savedProfile(disk)).nudges).toEqual({})
})
