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

test('a terminal renders ANSI foreground colours', async ({ app, screen, browser, daemon, sandbox }) => {
  await seedProject({ daemon, sandbox }, 'handbook')
  await app.open('/')
  await openNewTab(screen, 'Terminal')
  await terminal(screen).click()
  await run(browser, `printf '\\033[31mANSI-RED\\033[0m\\n'`)
  await expect(screen.getByText('ANSI-RED', { exact: true })).toBeVisible()
  await expect.poll(() => browser.evaluate(() => {
    const cell = [...document.querySelectorAll<HTMLElement>('.xterm-rows span')].find((span) => span.textContent === 'ANSI-RED')
    return cell ? getComputedStyle(cell).color : null
  })).toBe('rgb(204, 0, 0)')
})

test('a terminal sits evenly inside its pane, and a click on the space around it types into the shell', async ({ app, screen, browser, daemon, sandbox, disk }) => {
  await seedProject({ daemon, sandbox }, 'handbook')
  await app.open('/')
  await openNewTab(screen, 'Terminal')
  await expect.poll(() => browser.evaluate(() => document.querySelector('.xterm-screen') !== null)).toBe(true)
  const pane = (await terminal(screen).boundingBox())!
  const rows = (await browser.evaluate(() => {
    const { x, y, height } = document.querySelector('.xterm-screen')!.getBoundingClientRect()
    return { x, y, height }
  }))!
  expect(Math.round(rows.x - pane.x)).toBe(Math.round(rows.y - pane.y))
  expect(pane.y + pane.height - (rows.y + rows.height)).toBeGreaterThanOrEqual(rows.y - pane.y)

  await browser.mouse.move(pane.x + 2, pane.y + 60)
  await browser.mouse.down()
  await browser.mouse.up()
  await run(browser, 'echo typed > made.txt')
  expect(await waitForFile(disk, 'projects/handbook/made.txt')).toBe('typed\n')
})

test('the New tab button is square', async ({ app, screen, daemon, sandbox }) => {
  await seedProject({ daemon, sandbox }, 'handbook')
  await app.open('/')
  const { width, height } = (await screen.getByRole('button', 'New tab').boundingBox())!
  expect(width).toBe(height)
  expect(Number.isInteger(width)).toBe(true)
})
