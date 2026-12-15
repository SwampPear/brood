import { expect } from 'e2e'
import { test } from '../fixtures/brood.ts'
import { type Fixtures, openNewTab, run, seedProfiles, seedProject, waitForFile } from '../fixtures/helpers.ts'

const terminal = (screen: Fixtures['screen']) => screen.getByRole('tabpanel', 'Terminal')

const sessions = async ({ apiUrl }: Fixtures['daemon']) => (await (await fetch(`${apiUrl}/api/terminals`)).json()) as { session: string }[]

const terminalGround = (browser: Fixtures['browser']) =>
  browser.evaluate(() => {
    const surface = document.querySelector<HTMLElement>('.xterm-scrollable-element')
    return surface ? getComputedStyle(surface).backgroundColor : null
  })

test('a new terminal tab runs a shell in the project folder', async ({ app, screen, browser, daemon, sandbox, disk }) => {
  await seedProject({ daemon, sandbox }, 'handbook')
  await app.open('/')
  await openNewTab(screen, 'Terminal')
  await expect(screen.getByRole('tab', 'Terminal')).toHaveAttribute('aria-selected', 'true')
  await terminal(screen).click()
  await run(browser, 'echo made-in-the-terminal > made.txt')
  expect(await waitForFile(disk, 'projects/handbook/made.txt')).toBe('made-in-the-terminal\n')
})

test("a terminal opens in the project's repo when it has one", async ({ app, screen, browser, daemon, sandbox, disk }) => {
  await seedProject({ daemon, sandbox }, 'handbook', { '.repos/site/main.rs': 'x' })
  await app.open('/')
  await expect(screen.getByRole('treeitem', 'site')).toBeVisible()
  await openNewTab(screen, 'Terminal')
  await terminal(screen).click()
  await run(browser, 'echo here > made.txt')
  expect(await waitForFile(disk, 'projects/handbook/.repos/site/made.txt')).toBe('here\n')
})

test('a reload brings the tab back attached to the same shell', async ({ app, screen, browser, daemon, sandbox }) => {
  await seedProject({ daemon, sandbox }, 'handbook')
  await app.open('/')
  await openNewTab(screen, 'Terminal')
  await terminal(screen).click()
  await run(browser, 'MARK=the-same-shell')
  await run(browser, 'echo "set-$MARK"')
  await expect(screen.getByText('set-the-same-shell', { exact: true })).toBeVisible()

  await browser.reload()
  await expect(screen.getByText('set-the-same-shell', { exact: true })).toBeVisible()
  await terminal(screen).click()
  await run(browser, 'echo "[$MARK]"')
  await expect(screen.getByText('[the-same-shell]', { exact: true })).toBeVisible()
  await expect(screen.getByText(/shell this was attached to is gone/)).toBeHidden()
})

test('a terminal whose shell went with the daemon says so and opens a new one', async ({ app, screen, browser, daemon, sandbox }) => {
  await seedProject({ daemon, sandbox }, 'handbook')
  await app.open('/')
  await openNewTab(screen, 'Terminal')
  await terminal(screen).click()
  await run(browser, 'echo up-$((1+1))')
  await expect(screen.getByText('up-2', { exact: true })).toBeVisible()

  await daemon.restart()
  await expect(screen.getByText(/shell this was attached to is gone/)).toBeVisible()
  await terminal(screen).click()
  await run(browser, 'echo again-$((1+1))')
  await expect(screen.getByText('again-2', { exact: true })).toBeVisible()
})

test('closing a tab ends its shell', async ({ app, screen, daemon, sandbox }) => {
  await seedProject({ daemon, sandbox }, 'handbook')
  await app.open('/')
  await openNewTab(screen, 'Terminal')
  await expect.poll(async () => (await sessions(daemon)).length).toBe(1)
  await screen.getByRole('button', 'Close Terminal').click()
  await expect(screen.getByRole('tab', 'Terminal')).toBeHidden()
  await expect.poll(async () => (await sessions(daemon)).length).toBe(0)
})

test('a shell that exits takes its tab with it', async ({ app, screen, browser, daemon, sandbox }) => {
  await seedProject({ daemon, sandbox }, 'handbook')
  await app.open('/')
  await openNewTab(screen, 'Terminal')
  await terminal(screen).click()
  await run(browser, 'exit')
  await expect(screen.getByRole('tab', 'Terminal')).toBeHidden()
})

test('a terminal takes the ground of the theme and repaints when it changes', async ({ app, screen, browser, daemon, sandbox }) => {
  await seedProfiles({ daemon, sandbox }, [{ name: 'Personal', color: '#818cf8', theme: 'ink' }])
  await seedProject({ daemon, sandbox }, 'handbook')
  await app.open('/')
  await openNewTab(screen, 'Terminal')
  await expect.poll(() => terminalGround(browser)).toBe('rgb(22, 21, 20)')
  await terminal(screen).click()
  await run(browser, 'echo "[$COLORFGBG]"')
  await expect(screen.getByText('[15;0]', { exact: true })).toBeVisible()

  await screen.getByRole('button', 'Profiles').click()
  await screen.getByRole('menuitem', 'Profile Settings').click()
  await screen.getByRole('radio', 'Sand').click()
  await screen.getByRole('button', 'Save').click()
  await expect.poll(() => terminalGround(browser)).toBe('rgb(254, 252, 248)')
})
