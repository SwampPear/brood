import { execFileSync } from 'node:child_process'
import { mkdir, writeFile } from 'node:fs/promises'
import { dirname, join } from 'node:path'
import type { test } from './brood.ts'

export type Fixtures = Parameters<Parameters<typeof test>[1]>[0]
export type Screen = Fixtures['screen']

export const row = (screen: Screen, name: string) => screen.getByRole('treeitem', name)

export const git = (dir: string, ...args: string[]) =>
  execFileSync('git', ['-c', 'user.name=Shell', '-c', 'user.email=shell@example.com', ...args], {
    cwd: dir,
    encoding: 'utf8',
    stdio: ['ignore', 'pipe', 'pipe'],
  }).trim()

export async function writeIntoRepo(projectsDir: string, files: Record<string, string | Buffer>) {
  for (const [path, content] of Object.entries(files)) {
    const full = join(projectsDir, 'p', '.repos', 'r', path)
    if (path.endsWith('/')) await mkdir(full, { recursive: true })
    else {
      await mkdir(dirname(full), { recursive: true })
      await writeFile(full, content)
    }
  }
}

export async function openFromTree(app: Fixtures['app'], screen: Screen, ...path: string[]) {
  await app.open('/')
  for (const name of ['r', ...path]) await row(screen, name).click()
}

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

export async function chooseFromProjectsMenu(screen: Screen, item: string) {
  await screen.getByRole('button', 'Projects').tap()
  await screen.getByRole('menuitem', item).tap()
}

export async function switchProject(screen: Screen, name: string) {
  await chooseFromProjectsMenu(screen, 'Select Project')
  await screen.getByRole('menuitemradio', name).tap()
}

type Element = ReturnType<Screen['getByRole']>

export async function dragTab(browser: Fixtures['browser'], from: Element, to: Element, side: 'before' | 'after') {
  const start = (await from.boundingBox())!
  const end = (await to.boundingBox())!
  const y = start.y + start.height / 2
  const x = side === 'before' ? end.x + 3 : end.x + end.width - 3
  await browser.mouse.move(start.x + start.width / 3, y)
  await browser.mouse.down()
  await browser.mouse.move((start.x + x) / 2, y)
  await browser.mouse.move(x, y)
  await browser.mouse.move(x, y)
  await browser.mouse.up()
}
