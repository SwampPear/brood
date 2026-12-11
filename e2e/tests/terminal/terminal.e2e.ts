import { expect } from 'e2e'
import { test } from '../../fixtures/brood.ts'

type Fixtures = Parameters<Parameters<typeof test>[1]>[0]

async function run(browser: Fixtures['browser'], line: string) {
  await browser.keyboard.type(line)
  await browser.keyboard.press('Enter')
}

async function openNewTab(screen: Fixtures['screen'], item: string) {
  await screen.getByRole('button', 'New tab').click()
  await screen.getByRole('menuitem', item).click()
}

async function waitForFile(disk: Fixtures['disk'], path: string) {
  const deadline = Date.now() + 10_000
  while (!(await disk.exists(path))) {
    if (Date.now() > deadline) throw new Error(`${path} never appeared`)
    await new Promise((resolve) => setTimeout(resolve, 100))
  }
  return disk.read(path)
}

test.beforeEach(async ({ api }) => {
  await api.createProfile('tester')
  await api.createProject('p')
})

test('a new terminal tab runs a shell in the project folder', async ({ app, screen, browser, disk }) => {
  await app.open('/')
  await openNewTab(screen, 'Terminal')

  await expect(screen.getByRole('tab', 'Terminal')).toHaveAttribute('aria-selected', 'true')
  await screen.getByRole('tabpanel', 'Terminal').click()
  await run(browser, 'echo made-in-the-terminal > made.txt')

  expect(await waitForFile(disk, 'projects/p/made.txt')).toBe('made-in-the-terminal\n')
})

test('a reload brings the tab back attached to the same shell', async ({ app, screen, browser }) => {
  await app.open('/')
  await openNewTab(screen, 'Terminal')
  await screen.getByRole('tabpanel', 'Terminal').click()
  await run(browser, 'export MARK=still-the-same-shell')

  await browser.reload()
  await screen.getByRole('tab', 'Terminal').click()
  await screen.getByRole('tabpanel', 'Terminal').click()
  await run(browser, 'echo "[$MARK]"')

  await expect(screen.getByText('[still-the-same-shell]')).toBeVisible()
  await expect(screen.getByText(/shell this was attached to is gone/)).toBeHidden()
})

test('closing a tab ends its shell', async ({ app, screen, api }) => {
  await app.open('/')
  await openNewTab(screen, 'Terminal')
  await expect(screen.getByRole('tabpanel', 'Terminal')).toBeVisible()

  await screen.getByRole('button', 'Close Terminal').click()

  await expect(screen.getByRole('tab', 'Terminal')).toBeHidden()
  await expect(screen.getByRole('tabpanel', 'Terminal')).toBeHidden()
  expect(await api.request('DELETE', '/api/terminal?session=terminal%3A1')).toEqual({ closed: false })
})

test('⌘J shows and hides the bottom terminal, which keeps its shell while hidden', async ({ app, screen, browser, disk }) => {
  await app.open('/')
  const panel = screen.getByRole('region', 'Terminal panel')
  await expect(panel).toBeHidden()

  await browser.keyboard.press('Meta+j')
  await expect(panel).toBeVisible()
  await expect(panel.getByRole('button', 'Shell')).toHaveAttribute('aria-pressed', 'true')
  await panel.click()
  await run(browser, 'export MARK=kept-while-hidden')

  await browser.keyboard.press('Meta+j')
  await expect(panel).toBeHidden()

  await browser.keyboard.press('Meta+j')
  await expect(panel).toBeVisible()
  await panel.click()
  await run(browser, 'echo "$MARK" > panel.txt')
  expect(await waitForFile(disk, 'projects/p/panel.txt')).toBe('kept-while-hidden\n')

  await panel.getByRole('button', 'Hide terminal').click()
  await expect(panel).toBeHidden()
})

test('the bottom terminal opens an agent beside its shell from the agent buttons, and keeps both', async ({ app, screen, api, browser, disk }) => {
  await setProfile(api, { terminalAgentCommands: { claude: 'echo agent-$((40+2))' } })
  await app.open('/')
  await browser.keyboard.press('Meta+j')
  const panel = screen.getByRole('region', 'Terminal panel')
  await expect(panel.getByRole('button', 'Muse Code')).toBeVisible()
  await expect(panel.getByRole('button', 'Codex')).toBeVisible()
  await panel.click()
  await run(browser, 'export MARK=the-panel-shell')

  await panel.getByRole('button', 'Claude Code').click()
  await expect(panel.getByRole('button', 'Claude Code')).toHaveAttribute('aria-pressed', 'true')
  await expect(panel.getByText('agent-42')).toBeVisible()

  await panel.getByRole('button', 'Shell').click()
  await panel.click()
  await run(browser, 'echo "$MARK" > panel.txt')
  expect(await waitForFile(disk, 'projects/p/panel.txt')).toBe('the-panel-shell\n')
})

test('the bottom terminal goes away when its shell exits', async ({ app, screen, browser }) => {
  await app.open('/')
  await browser.keyboard.press('Meta+j')
  const panel = screen.getByRole('region', 'Terminal panel')
  await panel.click()
  await run(browser, 'exit')
  await expect(panel).toBeHidden()
})

async function setProfile(api: Fixtures['api'], changes: Record<string, unknown>) {
  await api.request('PUT', '/api/profiles', { from: 'tester', ...changes })
}

const terminalGround = (browser: Fixtures['browser']) =>
  browser.evaluate(() => {
    const surface = document.querySelector<HTMLElement>('.xterm-scrollable-element')
    return surface ? getComputedStyle(surface).backgroundColor : null
  })

test('the bottom terminal of a project with no repo is ended once a repo arrives, since it can no longer be shown', async ({ app, screen, api, browser, disk }) => {
  await app.open('/')
  await browser.keyboard.press('Meta+j')
  const panel = screen.getByRole('region', 'Terminal panel')
  await panel.click()
  await run(browser, 'pwd > panel.txt')
  await waitForFile(disk, 'projects/p/panel.txt')
  const sessions = async () =>
    ((await api.request('GET', '/api/terminals')) as { terminals: { session: string }[] }).terminals.map((one) => one.session)
  const projectPanel = await browser.evaluate(() => JSON.parse(localStorage.getItem('brood.terminal.panels') ?? '{}').p.project as string)
  expect(await sessions()).toContain(projectPanel)

  await api.request('POST', '/api/repos', { name: 'api', git: 'local' })

  await expect(screen.getByRole('treeitem', 'api', { exact: true })).toBeVisible()
  await expect.poll(sessions).not.toContain(projectPanel)
  await expect(panel).toBeHidden()
})

test('an agent picked from the new tab menu starts in its own tab, once', async ({ app, screen, api, browser }) => {
  await setProfile(api, { terminalAgentCommands: { claude: 'echo agent-$((40+2))' } })
  await app.open('/')
  await openNewTab(screen, 'Claude Code')

  await expect(screen.getByRole('tab', 'Claude Code')).toHaveAttribute('aria-selected', 'true')
  await expect(screen.getByText('agent-42')).toBeVisible()

  await browser.reload()
  await screen.getByRole('tab', 'Claude Code').click()
  await screen.getByRole('tabpanel', 'Claude Code').click()
  await run(browser, 'echo replayed-after-reload')
  await expect(screen.getByText('replayed-after-reload')).toHaveCount(1)
  await expect(screen.getByText('agent-42')).toHaveCount(1)
})

test('each agent in the menu opens a tab named after it', async ({ app, screen, api }) => {
  await setProfile(api, {
    terminalAgentCommands: { codex: 'echo codex-ran-$((40+2))' },
  })
  await app.open('/')
  await openNewTab(screen, 'Codex')

  await expect(screen.getByRole('tab', 'Codex')).toHaveAttribute('aria-selected', 'true')
  await expect(screen.getByText('codex-ran-42')).toBeVisible()
})

test('a terminal takes the ground of the theme and repaints when it changes', async ({ app, screen, api, browser }) => {
  await api.request('PUT', '/api/profiles', { from: 'tester', theme: 'ink' })
  await app.open('/')
  await openNewTab(screen, 'Terminal')
  await expect.poll(() => terminalGround(browser)).toBe('rgb(22, 21, 20)')
  await screen.getByRole('tabpanel', 'Terminal').click()
  await run(browser, 'echo "[$COLORFGBG]"')
  await expect(screen.getByText('[15;0]')).toBeVisible()

  await screen.getByRole('button', 'Profiles').tap()
  await screen.getByRole('menuitem', 'Settings').tap()
  await screen.getByRole('radio', 'Sand').tap()
  await screen.getByRole('button', 'Save').tap()
  await screen.getByRole('link', 'Back').tap()
  await expect.poll(() => terminalGround(browser)).toBe('rgb(254, 252, 248)')
})
