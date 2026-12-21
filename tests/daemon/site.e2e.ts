import { expect } from 'e2e'
import { execFileSync, spawn, type ChildProcess } from 'node:child_process'
import { once } from 'node:events'
import { cp, mkdir, writeFile } from 'node:fs/promises'
import { join } from 'node:path'
import { test } from '../fixtures/brood.ts'
import { openNewTab, row, run, seedProject, waitForFile } from '../fixtures/helpers.ts'

const binary = process.env.BROOD_E2E_BROOD!
const frontend = process.env.BROOD_E2E_FRONTEND!

async function startBrood(userDataDir: string, webDir: string, path: string) {
  const process_ = spawn(binary, [], {
    detached: true,
    stdio: ['ignore', 'pipe', 'pipe'],
    env: {
      PATH: path,
      HOME: process.env.HOME,
      SHELL: '/bin/zsh',
      ZDOTDIR: join(userDataDir, 'zsh'),
      BROOD_USER_DATA_DIR: userDataDir,
      BROOD_WEB_DIR: webDir,
    },
  })
  let output = ''
  process_.stdout!.on('data', (chunk: Buffer) => (output += chunk.toString()))
  process_.stderr!.on('data', (chunk: Buffer) => (output += chunk.toString()))
  const deadline = Date.now() + 120_000
  while (Date.now() < deadline) {
    const address = output.match(/brood's web interface is at (http:\/\/127\.0\.0\.1:\d+)/)?.[1]
    if (address && (await fetch(address).then((response) => response.ok).catch(() => false))) return { process_, address }
    if (process_.exitCode !== null) throw new Error(`brood stopped before its web interface was ready:\n${output}`)
    await new Promise((resolve) => setTimeout(resolve, 100))
  }
  throw new Error(`brood's web interface did not become ready:\n${output}`)
}

async function stopBrood(process_: ChildProcess) {
  if (process_.exitCode !== null || process_.signalCode !== null) return
  const exited = once(process_, 'exit')
  process.kill(-process_.pid!, 'SIGTERM')
  const timer = setTimeout(() => process.kill(-process_.pid!, 'SIGKILL'), 5_000)
  await exited
  clearTimeout(timer)
}

for (const host of ['127.0.0.1', 'localhost']) {
  test(`brood serves its web interface separately from the api on ${host}`, async ({ app, screen, browser, daemon, sandbox, disk }) => {
    const folder = await seedProject({ daemon, sandbox }, 'handbook', { 'notes.md': 'x' })
    const userDataDir = join(sandbox.root, 'served-user-data')
    const webDir = join(sandbox.root, 'served-frontend')
    await mkdir(join(userDataDir, 'zsh'), { recursive: true })
    await mkdir(webDir)
    await writeFile(join(userDataDir, 'config.json'), JSON.stringify({ openProject: folder, projectFolders: [folder] }))
    await cp(frontend, webDir, { recursive: true, filter: (source) => !source.includes('/node_modules') && !source.includes('/.next') })
    execFileSync('npm', ['ci', '--silent'], { cwd: webDir, stdio: 'inherit' })
    const { process_, address } = await startBrood(userDataDir, webDir, `${join(sandbox.root, 'bin')}:${process.env.PATH}`)
    try {
      await app.open(address.replace('127.0.0.1', host))
      await expect(row(screen, 'notes')).toBeVisible()
      await openNewTab(screen, 'Terminal')
      await expect(screen.getByRole('textbox', 'Terminal input')).toBeFocused()
      await run(browser, 'echo served > made.md')
      expect(await waitForFile(disk, 'projects/handbook/made.md')).toBe('served\n')
      await expect(row(screen, 'made')).toBeVisible()
    } finally {
      await stopBrood(process_)
    }
  })
}
