import { execFileSync } from 'node:child_process'
import { mkdir, writeFile } from 'node:fs/promises'
import { dirname, join } from 'node:path'
import type { test } from './brood.ts'

export type Fixtures = Parameters<Parameters<typeof test>[1]>[0]
export type Screen = Fixtures['screen']

export const row = (screen: Screen, name: string) => screen.getByRole('treeitem', name)

export async function openNewTab(screen: Screen, item: string) {
  await screen.getByRole('button', 'New tab').click()
  await screen.getByRole('menuitem', item).click()
}

// Types a line into whatever has the keyboard, and runs it.
export async function run(browser: Fixtures['browser'], line: string) {
  await browser.keyboard.type(line)
  await browser.keyboard.press('Enter')
}

export async function waitForFile(disk: Fixtures['disk'], path: string) {
  const deadline = Date.now() + 10_000
  while (!(await disk.exists(path)) || (await disk.read(path)) === '') {
    if (Date.now() > deadline) throw new Error(`${path} never appeared`)
    await new Promise((resolve) => setTimeout(resolve, 100))
  }
  return disk.read(path)
}

// Makes a project in the sandbox, its notes and its repos' files as paths from the project folder (`.repos/site/src/main.rs`), and opens it.
export async function seedProject(fixtures: Pick<Fixtures, 'daemon' | 'sandbox'>, name: string, files: Record<string, string> = {}) {
  const folder = join(fixtures.sandbox.projectsDir, name)
  await mkdir(join(folder, '.repos'), { recursive: true })
  for (const [path, content] of Object.entries(files)) {
    await mkdir(dirname(join(folder, path)), { recursive: true })
    await writeFile(join(folder, path), content)
  }
  const response = await fetch(`${fixtures.daemon.apiUrl}/api/projects/open`, {
    method: 'PUT',
    headers: { 'content-type': 'application/json' },
    body: JSON.stringify({ folder }),
  })
  if (!response.ok) throw new Error(`opening ${folder} answered ${response.status}`)
  return folder
}

// Runs git with nothing read from the person's own config.
export const git = (dir: string, ...args: string[]) =>
  execFileSync('git', ['-c', 'user.name=Test', '-c', 'user.email=test@example.com', ...args], {
    cwd: dir,
    encoding: 'utf8',
    stdio: ['ignore', 'pipe', 'pipe'],
    env: { PATH: process.env.PATH, GIT_CONFIG_GLOBAL: '/dev/null', GIT_CONFIG_NOSYSTEM: '1' },
  }).trim()

// Makes a project whose repo `api` is a repository on main, with its files in one commit, and opens it.
export async function seedRepository(fixtures: Pick<Fixtures, 'daemon' | 'sandbox'>, files: Record<string, string> = { 'main.go': 'x' }) {
  const folder = await seedProject(fixtures, 'handbook', {
    'notes.md': 'x',
    ...Object.fromEntries(Object.entries(files).map(([path, content]) => [`.repos/api/${path}`, content])),
  })
  const repo = join(folder, '.repos/api')
  git(repo, 'init', '--quiet', '--initial-branch=main')
  git(repo, 'add', '.')
  git(repo, 'commit', '--quiet', '--message=first')
  return { folder, repo, worktrees: join(folder, '.brood/worktrees/api') }
}

// The locator's click has no button but the primary, so a right or middle click is sent to the element as the event the page would get.
function clickWith(browser: Fixtures['browser'], role: string, name: string, kind: 'contextmenu' | 'auxclick') {
  return browser.evaluate(
    ({ role, name, kind }) => {
      const element = document.querySelector(`[role="${role}"][aria-label="${name}"]`)
      if (!element) throw new Error(`no ${role} named ${name}`)
      const { left, top, width, height } = element.getBoundingClientRect()
      const init = {
        bubbles: true,
        cancelable: true,
        button: kind === 'auxclick' ? 1 : 2,
        clientX: left + width / 2,
        clientY: top + height / 2,
      }
      element.dispatchEvent(new MouseEvent(kind, init))
      return true
    },
    { role, name, kind },
  )
}

export const rightClick = (browser: Fixtures['browser'], role: string, name: string) => clickWith(browser, role, name, 'contextmenu')
export const middleClick = (browser: Fixtures['browser'], role: string, name: string) => clickWith(browser, role, name, 'auxclick')

type Element = ReturnType<Screen['getByRole']>

// Drags one element onto another with the mouse, ending on its left edge, its right edge, or the strip just past it.
export async function dragTab(browser: Fixtures['browser'], from: Element, to: Element, side: 'before' | 'after' | 'past') {
  const start = (await from.boundingBox())!
  const end = (await to.boundingBox())!
  const y = start.y + start.height / 2
  const x = side === 'before' ? end.x + 3 : side === 'after' ? end.x + end.width - 3 : end.x + end.width + 20
  await browser.mouse.move(start.x + start.width / 3, y)
  await browser.mouse.down()
  await browser.mouse.move((start.x + x) / 2, y)
  await browser.mouse.move(x, y)
  await browser.mouse.move(x, y)
  await browser.mouse.up()
}

// Writes the profiles the daemon opens on, Personal the open one, and restarts the daemon so it reads them.
export async function seedProfiles(
  fixtures: Pick<Fixtures, 'daemon' | 'sandbox'>,
  profiles: { name: string; color: string; theme?: string; terminalAgentCommands?: Record<string, string> }[] = [
    { name: 'Personal', color: '#818cf8' },
    { name: 'Work', color: '#34d399' },
  ],
) {
  await writeFile(join(fixtures.sandbox.userDataDir, 'config.json'), JSON.stringify({ profile: profiles[0].name, profiles }))
  await fixtures.daemon.restart()
}

// Calls one of brood's tools as the agent whose shell was given this url.
export async function callTool(url: string, name: string, args: Record<string, unknown>, origin?: string) {
  const response = await fetch(url, {
    method: 'POST',
    headers: {
      'content-type': 'application/json',
      accept: 'application/json, text/event-stream',
      ...(origin && { origin }),
    },
    body: JSON.stringify({
      jsonrpc: '2.0',
      id: 1,
      method: 'tools/call',
      params: { name, arguments: args },
    }),
  })
  return {
    status: response.status,
    said: response.ok ? ((await response.json()).result.content[0].text as string) : '',
  }
}
