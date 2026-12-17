import { expect } from 'e2e'
import { test } from '../fixtures/brood.ts'
import { type Fixtures, run, seedProfiles, seedProject, waitForFile } from '../fixtures/helpers.ts'

const panelOf = (screen: Fixtures['screen']) => screen.getByRole('region', 'Terminal panel')

test('⌘J shows and hides the bottom terminal, which keeps its shell while hidden and over a reload', async ({
  app,
  screen,
  browser,
  daemon,
  sandbox,
  disk,
}) => {
  await seedProject({ daemon, sandbox }, 'handbook')
  await app.open('/')
  await expect(screen.getByRole('button', 'New tab')).toBeVisible()
  await expect(panelOf(screen)).toBeHidden()
  await browser.keyboard.press('Meta+j')
  await expect(panelOf(screen).getByRole('button', 'Shell')).toHaveAttribute('aria-pressed', 'true')
  await panelOf(screen).click()
  await run(browser, 'MARK=kept')
  await browser.keyboard.press('Meta+j')
  await expect(panelOf(screen)).toBeHidden()

  await browser.keyboard.press('Meta+j')
  await expect(panelOf(screen)).toBeVisible()
  await browser.reload()
  await expect(panelOf(screen).getByText(/% MARK=kept/)).toBeVisible()
  await panelOf(screen).click()
  await run(browser, 'echo "$MARK" > panel.txt')
  expect(await waitForFile(disk, 'projects/handbook/panel.txt')).toBe('kept\n')
  await screen.getByRole('button', 'Hide terminal').click()
  await expect(panelOf(screen)).toBeHidden()
})

test('the bottom terminal opens an agent beside its shell, and goes when the last of them exits', async ({
  app,
  screen,
  browser,
  daemon,
  sandbox,
  disk,
}) => {
  await seedProfiles({ daemon, sandbox }, [{ name: 'Personal', color: '#818cf8', terminalAgentCommands: { claude: 'echo agent-$((40+2))' } }])
  await seedProject({ daemon, sandbox }, 'handbook')
  await app.open('/')
  await expect(screen.getByRole('button', 'New tab')).toBeVisible()
  await browser.keyboard.press('Meta+j')
  await panelOf(screen).click()
  await run(browser, 'MARK=the-shell')
  await panelOf(screen).getByRole('button', 'Claude Code').click()
  await expect(panelOf(screen).getByText('agent-42', { exact: true })).toBeVisible()

  await panelOf(screen).getByRole('button', 'Shell').click()
  await panelOf(screen).click()
  await run(browser, 'echo "$MARK" > panel.txt')
  expect(await waitForFile(disk, 'projects/handbook/panel.txt')).toBe('the-shell\n')

  await run(browser, 'exit')
  await expect(panelOf(screen).getByRole('button', 'Claude Code')).toHaveAttribute('aria-pressed', 'true')
  await panelOf(screen).click()
  await run(browser, 'exit')
  await expect(panelOf(screen)).toBeHidden()
})

test('the bottom terminal is resized by its edge and keeps its height', async ({ app, screen, browser, daemon, sandbox }) => {
  await seedProject({ daemon, sandbox }, 'handbook')
  await app.open('/')
  await expect(screen.getByRole('button', 'New tab')).toBeVisible()
  await browser.keyboard.press('Meta+j')
  const height = async () => (await panelOf(screen).boundingBox())!.height
  const before = await height()
  await screen.getByRole('separator', 'Resize terminal panel').press('ArrowUp')
  await expect.poll(height).toBe(before + 16)
  await browser.reload()
  await expect.poll(height).toBe(before + 16)
})
