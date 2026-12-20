import { spawn, type ChildProcess } from 'node:child_process'
import { once } from 'node:events'
import { chmod, cp, mkdir, mkdtemp, readdir, readFile, realpath, rm, stat, writeFile } from 'node:fs/promises'
import { homedir, platform, tmpdir } from 'node:os'
import { join, relative } from 'node:path'
import { test as base } from '@e2e-dev/web'

export interface Daemon {
  apiUrl: string
  userDataDir: string
  stderr: () => string
  restart: () => Promise<void>
}

export interface Disk {
  read: (path: string) => Promise<string>
  readJson: <Value = unknown>(path: string) => Promise<Value>
  exists: (path: string) => Promise<boolean>
  list: (path: string) => Promise<string[]>
}

export interface Sandbox {
  root: string
  userDataDir: string
  projectsDir: string // The folder the tests make their projects in.
  openedOnGitHub: string // What the daemon is told was opened in any repo, as GitHub lists pull requests; nothing until it is written.
  extensionsDir: string // A copy of the built extensions, which a test can add one of its own to.
  chosenFolder: string // The folder dialog the daemon opens is answered with the path written here, and cancelled while nothing is.
}

// Stands in for osascript and zenity on the daemon's PATH, so the native folder dialog never opens during a run.
const fakeFolderDialog = `#!/bin/sh
answer="$(dirname "$0")/../chosen-folder"
if [ -f "$answer" ]; then cat "$answer"; else echo "execution error: User canceled. (-128)" >&2; exit 1; fi
`

// Stands in for gh, so no test reaches GitHub or the person's login.
const fakeGitHub = `#!/bin/sh
opened="$(dirname "$0")/../opened-on-github.json"
if [ -f "$opened" ]; then cat "$opened"; else echo "[]"; fi
`

function requiredEnv(name: string): string {
  const value = process.env[name]
  if (!value) throw new Error(`${name} is not set: run the suite through its Makefile`)
  return value
}

const apiPort = requiredEnv('BROOD_E2E_API_PORT')
const daemonBinary = requiredEnv('BROOD_E2E_DAEMON')
const builtExtensionsDir = requiredEnv('BROOD_E2E_EXTENSIONS')
const builtSiteDir = requiredEnv('BROOD_E2E_SITE')
const webOrigin = `http://127.0.0.1:${requiredEnv('BROOD_E2E_WEB_PORT')}`
const keepSandbox = process.env.E2E_KEEP_SANDBOX === '1'

function realDefaultDirs(): string[] {
  const configDir =
    platform() === 'darwin' ? join(homedir(), 'Library', 'Application Support') : (process.env.XDG_CONFIG_HOME ?? join(homedir(), '.config'))
  return [join(configDir, 'brood')]
}

function assertInsideSandbox(sandbox: string, dir: string) {
  const path = relative(sandbox, dir)
  if (path.startsWith('..') || path === '') throw new Error(`${dir} is outside the sandbox ${sandbox}`)
  for (const real of realDefaultDirs()) if (!relative(real, dir).startsWith('..')) throw new Error(`${dir} is inside the real data directory ${real}`)
}

async function waitForStartup(apiUrl: string, daemon: ChildProcess, stderr: () => string) {
  const deadline = Date.now() + 10_000
  while (Date.now() < deadline) {
    if (daemon.exitCode !== null) throw new Error(`the daemon exited with ${daemon.exitCode}:\n${stderr()}`)
    try {
      if ((await fetch(`${apiUrl}/api/health`)).ok) return
    } catch {}
    await new Promise((resolve) => setTimeout(resolve, 50))
  }
  throw new Error(`the daemon never answered ${apiUrl}/api/health:\n${stderr()}`)
}

async function stopDaemon(daemon: ChildProcess) {
  if (daemon.exitCode !== null || daemon.signalCode !== null) return
  const exited = once(daemon, 'exit')
  process.kill(-daemon.pid!, 'SIGTERM')
  const killTimer = setTimeout(() => process.kill(-daemon.pid!, 'SIGKILL'), 5_000)
  await exited
  clearTimeout(killTimer)
}

export const test = base.extend<{ sandbox: Sandbox; daemon: Daemon; disk: Disk }>({
  sandbox: async ({}, use) => {
    const root = await realpath(await mkdtemp(join(tmpdir(), 'brood-e2e-')))
    const sandbox = {
      root,
      userDataDir: join(root, 'userData'),
      projectsDir: join(root, 'projects'),
      openedOnGitHub: join(root, 'opened-on-github.json'),
      extensionsDir: join(root, 'extensions'),
      chosenFolder: join(root, 'chosen-folder'),
    }
    await cp(builtExtensionsDir, sandbox.extensionsDir, { recursive: true })
    await mkdir(join(root, 'bin'))
    const programs = { osascript: fakeFolderDialog, zenity: fakeFolderDialog, kdialog: fakeFolderDialog, gh: fakeGitHub }
    for (const [program, script] of Object.entries(programs)) {
      await writeFile(join(root, 'bin', program), script)
      await chmod(join(root, 'bin', program), 0o755)
    }
    await mkdir(join(root, 'zsh')) // No startup files of the person's own in a shell a test opens.
    await mkdir(sandbox.userDataDir)
    await mkdir(sandbox.projectsDir)
    assertInsideSandbox(root, sandbox.userDataDir)
    assertInsideSandbox(root, sandbox.projectsDir)
    try {
      await use(sandbox)
    } finally {
      if (keepSandbox) console.log(`kept the sandbox at ${root}`)
      else await rm(root, { recursive: true, force: true })
    }
  },

  daemon: [
    async ({ sandbox }, use) => {
      const apiUrl = `http://127.0.0.1:${apiPort}`
      let output = ''
      let process_: ChildProcess | undefined
      const start = async () => {
        process_ = spawn(daemonBinary, [], {
          detached: true,
          stdio: ['ignore', 'ignore', 'pipe'],
          env: {
            PATH: `${join(sandbox.root, 'bin')}:${process.env.PATH}`,
            HOME: process.env.HOME,
            SHELL: '/bin/zsh',
            ZDOTDIR: join(sandbox.root, 'zsh'),
            BROOD_PORT: apiPort,
            BROOD_WEB_ORIGINS: webOrigin,
            BROOD_USER_DATA_DIR: sandbox.userDataDir,
            BROOD_EXTENSIONS_DIR: sandbox.extensionsDir,
            BROOD_SITE_DIR: builtSiteDir,
            BROOD_GITHUB_POLL_SECONDS: '1',
          },
        })
        process_.stderr!.on('data', (chunk: Buffer) => (output += chunk.toString()))
        await waitForStartup(apiUrl, process_, () => output)
      }
      try {
        await start()
        await use({
          apiUrl,
          userDataDir: sandbox.userDataDir,
          stderr: () => output,
          restart: async () => {
            await stopDaemon(process_!)
            await start()
          },
        })
      } finally {
        if (process_) await stopDaemon(process_)
      }
    },
    { auto: true },
  ],

  disk: async ({ sandbox }, use) => {
    const sandboxPath = (path: string) => {
      const full = join(sandbox.root, path)
      assertInsideSandbox(sandbox.root, full)
      return full
    }
    await use({
      read: (path) => readFile(sandboxPath(path), 'utf8'),
      readJson: async (path) => JSON.parse(await readFile(sandboxPath(path), 'utf8')),
      exists: async (path) => {
        try {
          await stat(sandboxPath(path))
          return true
        } catch {
          return false
        }
      },
      list: async (path) => (await readdir(sandboxPath(path))).sort(),
    })
  },
})
