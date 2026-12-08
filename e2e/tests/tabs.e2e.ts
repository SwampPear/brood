import { join } from 'node:path'
import { expect } from 'e2e'
import { test } from '../fixtures/brood.ts'

type Fixtures = Parameters<Parameters<typeof test>[1]>[0]

const GUTTER = 4

async function run(browser: Fixtures['browser'], line: string) {
  await browser.keyboard.type(line)
  await browser.keyboard.press('Enter')
}

async function waitForFile(disk: Fixtures['disk'], path: string) {
  const deadline = Date.now() + 10_000
  while (!(await disk.exists(path))) {
    if (Date.now() > deadline) throw new Error(`${path} never appeared`)
    await new Promise((resolve) => setTimeout(resolve, 100))
  }
  return disk.read(path)
}

async function openTerminals(screen: Fixtures['screen'], count: number) {
  for (let made = 0; made < count; made++) {
    await screen.getByRole('button', 'New tab').click()
    await screen.getByRole('menuitem', 'Terminal').click()
  }
  const tabs = screen.getByRole('tab', 'Terminal')
  await expect(tabs).toHaveCount(count)
  return tabs
}

async function typeInShownTerminal(screen: Fixtures['screen'], browser: Fixtures['browser'], line: string) {
  await screen.getByRole('tabpanel', 'Terminal').click()
  await run(browser, line)
}

async function chooseFromTabMenu(tab: ReturnType<Fixtures['screen']['getByRole']>, screen: Fixtures['screen'], item: string) {
  await tab.secondaryTap()
  await screen.getByRole('menuitem', item).click()
}

async function switchProject(screen: Fixtures['screen'], name: string) {
  await screen.getByRole('button', 'Projects').tap()
  await screen.getByRole('menuitem', 'Recent').tap()
  await screen.getByRole('menuitemradio', name).tap()
}

test.beforeEach(async ({ api }) => {
  await api.createProfile('tester')
  await api.createProject('p')
})

test('the new tab button stands after the last tab, square and as tall as a tab', async ({ app, screen }) => {
  await app.open('/')
  await openTerminals(screen, 1)

  const button = await screen.getByRole('button', 'New tab').boundingBox()
  const lastTab = await screen.getByRole('tab', 'Terminal').nth(0).boundingBox()
  expect(button!.x).toBeGreaterThan(lastTab!.x + lastTab!.width)
  expect(button!.height).toBe(lastTab!.height)
  expect(button!.width).toBe(button!.height)
})

test('the new tab button opens its menu on hover and offers a terminal and each agent', async ({ app, screen }) => {
  await app.open('/')
  await screen.getByRole('button', 'New tab').hover()

  const menu = screen.getByRole('menu', 'New tab')
  await expect(menu).toBeVisible()
  await expect(menu.getByRole('menuitem', 'Terminal')).toBeVisible()
  await expect(menu.getByRole('menuitem', 'Claude Code')).toBeVisible()
  await expect(menu.getByRole('menuitem', 'Muse Code')).toBeVisible()
  await expect(menu.getByRole('menuitem', 'Codex')).toBeVisible()
})

test('the top bar is one row: tab, button and profile picker share a height and a centre line', async ({ app, screen }) => {
  await app.open('/')
  await openTerminals(screen, 1)

  const tab = await screen.getByRole('tab', 'Terminal').boundingBox()
  const button = await screen.getByRole('button', 'New tab').boundingBox()
  const profile = await screen.getByRole('group', 'Profile').boundingBox()
  const centre = (box: typeof tab) => box!.y + box!.height / 2
  expect(button!.height).toBe(tab!.height)
  expect(profile!.height).toBe(tab!.height)
  expect(centre(button)).toBe(centre(tab))
  expect(centre(profile)).toBe(centre(tab))
})

test('the top bar stands a gutter from the window edge and from the pane below it', async ({ app, screen }) => {
  await app.open('/')
  await openTerminals(screen, 1)

  const tab = await screen.getByRole('tab', 'Terminal').boundingBox()
  const pane = await screen.getByRole('tabpanel', 'Terminal').boundingBox()
  expect(tab!.y).toBe(GUTTER)
  expect(pane!.y - (tab!.y + tab!.height)).toBe(GUTTER)
})

test('the tabs and the button stand a gutter apart', async ({ app, screen }) => {
  await app.open('/')
  const tabs = await openTerminals(screen, 2)

  const button = await screen.getByRole('button', 'New tab').boundingBox()
  const first = await tabs.nth(0).boundingBox()
  const second = await tabs.nth(1).boundingBox()
  expect(second!.x - (first!.x + first!.width)).toBe(GUTTER)
  expect(button!.x - (second!.x + second!.width)).toBe(GUTTER)
})

test('each tab runs a shell of its own, and picking a tab shows it', async ({ app, screen, browser, disk }) => {
  await app.open('/')
  const tabs = await openTerminals(screen, 2)
  await tabs.nth(0).click()
  await typeInShownTerminal(screen, browser, 'export MARK=first')

  await tabs.nth(1).click()
  await expect(tabs.nth(1)).toHaveAttribute('aria-selected', 'true')
  await typeInShownTerminal(screen, browser, 'echo "[$MARK]" > second.txt')
  expect(await waitForFile(disk, 'home/p/second.txt')).toBe('[]\n')

  await tabs.nth(0).click()
  await typeInShownTerminal(screen, browser, 'echo "[$MARK]" > first.txt')
  expect(await waitForFile(disk, 'home/p/first.txt')).toBe('[first]\n')
})

test('Enter on a focused tab shows it', async ({ app, screen }) => {
  await app.open('/')
  const tabs = await openTerminals(screen, 2)

  await tabs.nth(0).focus()
  await tabs.nth(0).press('Enter')

  await expect(tabs.nth(0)).toHaveAttribute('aria-selected', 'true')
})

test('closing the tab on show shows the one after it, or the one before it at the end', async ({ app, screen }) => {
  await app.open('/')
  const tabs = await openTerminals(screen, 3)
  await tabs.nth(1).click()

  await chooseFromTabMenu(tabs.nth(1), screen, 'Close')
  await expect(tabs).toHaveCount(2)
  await expect(tabs.nth(1)).toHaveAttribute('aria-selected', 'true')

  await chooseFromTabMenu(tabs.nth(1), screen, 'Close')
  await expect(tabs).toHaveCount(1)
  await expect(tabs.nth(0)).toHaveAttribute('aria-selected', 'true')
})

test('closing a tab not on show leaves the one on show', async ({ app, screen }) => {
  await app.open('/')
  const tabs = await openTerminals(screen, 2)

  await screen.getByRole('button', 'Close Terminal').nth(0).click()

  await expect(tabs).toHaveCount(1)
  await expect(tabs.nth(0)).toHaveAttribute('aria-selected', 'true')
})

test('close others, from a tab’s menu, closes every tab but that one and ends their shells', async ({ app, screen, api }) => {
  await app.open('/')
  const tabs = await openTerminals(screen, 3)

  await chooseFromTabMenu(tabs.nth(0), screen, 'Close others')

  await expect(tabs).toHaveCount(1)
  await expect(tabs.nth(0)).toHaveAttribute('aria-selected', 'true')
  expect(await api.request('DELETE', '/api/terminal?session=terminal%3A2')).toEqual({ closed: false })
  expect(await api.request('DELETE', '/api/terminal?session=terminal%3A3')).toEqual({ closed: false })
})

test('close to the right keeps the tabs before it', async ({ app, screen }) => {
  await app.open('/')
  const tabs = await openTerminals(screen, 3)

  await chooseFromTabMenu(tabs.nth(0), screen, 'Close to the right')

  await expect(tabs).toHaveCount(1)
})

test('close to the right and close others are left out where there is nothing to close', async ({ app, screen }) => {
  await app.open('/')
  const tabs = await openTerminals(screen, 1)

  await tabs.nth(0).secondaryTap()

  await expect(screen.getByRole('menuitem', 'Close all')).toBeVisible()
  await expect(screen.getByRole('menuitem', 'Close to the right')).toHaveCount(0)
  await expect(screen.getByRole('menuitem', 'Close others')).toHaveCount(0)
})

test('close all empties the strip and shows the main area again', async ({ app, screen, api }) => {
  await app.open('/')
  const tabs = await openTerminals(screen, 2)

  await chooseFromTabMenu(tabs.nth(0), screen, 'Close all')

  await expect(tabs).toHaveCount(0)
  await expect(screen.getByRole('tabpanel', 'Terminal')).toHaveCount(0)
  expect(await api.request('DELETE', '/api/terminal?session=terminal%3A1')).toEqual({ closed: false })
})

test('a tab goes away when its shell exits', async ({ app, screen, browser }) => {
  await app.open('/')
  const tabs = await openTerminals(screen, 2)

  await typeInShownTerminal(screen, browser, 'exit')

  await expect(tabs).toHaveCount(1)
  await expect(tabs.nth(0)).toHaveAttribute('aria-selected', 'true')
})

test('the tab strip, and the tab on show, come back after a reload', async ({ app, screen, browser }) => {
  await app.open('/')
  const tabs = await openTerminals(screen, 2)
  await tabs.nth(0).click()

  await browser.reload()

  await expect(tabs).toHaveCount(2)
  await expect(tabs.nth(0)).toHaveAttribute('aria-selected', 'true')
})

test('each project keeps its own tabs, and its shells run on while another is open', async ({ app, screen, browser, api, disk }) => {
  await api.createProject('q')
  await app.open('/')
  await switchProject(screen, 'p')
  const tabs = await openTerminals(screen, 2)
  await typeInShownTerminal(screen, browser, 'export MARK=kept-in-p')

  await switchProject(screen, 'q')
  await expect(tabs).toHaveCount(0)
  await openTerminals(screen, 1)

  await switchProject(screen, 'p')
  await expect(tabs).toHaveCount(2)
  await expect(tabs.nth(1)).toHaveAttribute('aria-selected', 'true')
  await typeInShownTerminal(screen, browser, 'echo "$MARK" > back.txt')
  expect(await waitForFile(disk, 'home/p/back.txt')).toBe('kept-in-p\n')
})

test('the last tab’s menu leaves out close to the right but keeps close others', async ({ app, screen }) => {
  await app.open('/')
  const tabs = await openTerminals(screen, 2)

  await tabs.nth(1).secondaryTap()

  await expect(screen.getByRole('menuitem', 'Close others')).toBeVisible()
  await expect(screen.getByRole('menuitem', 'Close to the right')).toHaveCount(0)
})

async function chooseFromProjectsMenu(screen: Fixtures['screen'], item: string) {
  await screen.getByRole('button', 'Projects').tap()
  await screen.getByRole('menuitem', item).tap()
}

async function renameOpenProject(screen: Fixtures['screen'], backend: Fixtures['backend'], name: string) {
  await chooseFromProjectsMenu(screen, 'Settings')
  const settings = screen.getByRole('tabpanel', 'Project')
  await settings.getByLabel('Name').fill(name)
  await settings.getByRole('button', 'Rename').tap()
  await expect(settings.getByText(join(backend.homeDir, name))).toBeVisible()
  await screen.getByRole('link', 'Back').tap()
}

test('a renamed project keeps its tabs, attached to the same shells', async ({ app, screen, browser, disk, backend }) => {
  await app.open('/')
  const tabs = await openTerminals(screen, 2)
  await typeInShownTerminal(screen, browser, 'export MARK=kept-through-rename')

  await renameOpenProject(screen, backend, 'renamed')

  await expect(tabs).toHaveCount(2)
  await expect(tabs.nth(1)).toHaveAttribute('aria-selected', 'true')
  await typeInShownTerminal(screen, browser, 'echo "$MARK" > after-rename.txt')
  expect(await waitForFile(disk, 'home/renamed/after-rename.txt')).toBe('kept-through-rename\n')
  await expect(screen.getByText(/shell this was attached to is gone/)).toBeHidden()
})

test('a renamed project keeps its bottom terminal and shell', async ({ app, screen, browser, disk, backend }) => {
  await app.open('/')
  await browser.keyboard.press('Meta+j')
  const panel = screen.getByRole('region', 'Terminal panel')
  await panel.click()
  await run(browser, 'export MARK=panel-through-rename')

  await renameOpenProject(screen, backend, 'renamed')

  await expect(panel).toBeVisible()
  await panel.click()
  await run(browser, 'echo "$MARK" > panel-after-rename.txt')
  expect(await waitForFile(disk, 'home/renamed/panel-after-rename.txt')).toBe('panel-through-rename\n')
})

test('deleting a project closes its tabs and ends their shells', async ({ app, screen, api }) => {
  await api.createProject('q')
  await app.open('/')
  await switchProject(screen, 'p')
  await openTerminals(screen, 2)

  await chooseFromProjectsMenu(screen, 'Settings')
  await screen.getByRole('tabpanel', 'Project').getByRole('button', 'Delete Project').tap()
  await screen.getByRole('dialog', 'Delete p?').getByLabel('Type p to confirm').fill('p')
  await screen.getByRole('dialog', 'Delete p?').getByRole('button', 'Delete Project').tap()
  await expect(screen.getByRole('tabpanel', 'Project').getByLabel('Name')).toHaveValue('q')
  await screen.getByRole('link', 'Back').tap()

  await expect(screen.getByRole('tab', 'Terminal')).toHaveCount(0)
  await api.createProject('p')
  await expect(screen.getByRole('tab', 'Terminal')).toHaveCount(0)
  expect(await api.request('DELETE', '/api/terminal?session=terminal%3A1')).toEqual({ closed: false })
  expect(await api.request('DELETE', '/api/terminal?session=terminal%3A2')).toEqual({ closed: false })
})

test('after the backend restarts, a tab’s new shell opens in its own project, not the open one', async ({
  app,
  screen,
  browser,
  api,
  backend,
  disk,
}) => {
  await api.createProject('q')
  await app.open('/')
  await switchProject(screen, 'p')
  await openTerminals(screen, 1)
  await switchProject(screen, 'q')

  await backend.restart()
  await switchProject(screen, 'p')
  const tabs = screen.getByRole('tab', 'Terminal')
  await tabs.nth(0).click()
  await expect(screen.getByText(/shell this was attached to is gone/)).toBeVisible()
  await typeInShownTerminal(screen, browser, 'pwd > where.txt')

  expect(await waitForFile(disk, 'home/p/where.txt')).toMatch(/\/p\n$/)
})

test('deleting all data closes every tab and ends their shells', async ({ app, screen, api }) => {
  await api.createProject('q')
  await app.open('/')
  await openTerminals(screen, 1)
  await switchProject(screen, 'p')
  await openTerminals(screen, 1)

  await chooseFromProjectsMenu(screen, 'Settings')
  await screen.getByRole('tab', 'Account').tap()
  await screen.getByRole('button', 'Delete All Data…').tap()
  await screen.getByRole('dialog', 'Delete all data?').getByLabel('Type delete all data to confirm').fill('delete all data')
  await screen.getByRole('dialog', 'Delete all data?').getByRole('button', 'Delete All Data').tap()
  await expect(screen.getByRole('dialog', 'Welcome to Brood')).toBeVisible()

  expect(await api.request('DELETE', '/api/terminal?session=terminal%3A1')).toEqual({ closed: false })
  expect(await api.request('DELETE', '/api/terminal?session=terminal%3A2')).toEqual({ closed: false })
})

test('the settings page shows no tab strip, and a terminal tab is still there after going back', async ({ app, screen }) => {
  await app.open('/')
  await openTerminals(screen, 1)

  await chooseFromProjectsMenu(screen, 'Settings')
  await expect(screen.getByRole('tabpanel', 'Project')).toBeVisible()
  await expect(screen.getByRole('tablist', 'Open tabs')).toHaveCount(0)

  await screen.getByRole('link', 'Back').tap()
  await expect(screen.getByRole('tab', 'Terminal')).toHaveAttribute('aria-selected', 'true')
  await expect(screen.getByRole('tabpanel', 'Terminal')).toBeVisible()
})
