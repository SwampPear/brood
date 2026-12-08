import { spawn, type ChildProcess } from 'node:child_process'
import { once } from 'node:events'
import { chmod, mkdir, mkdtemp, readdir, readFile, realpath, rm, stat, writeFile } from 'node:fs/promises'
import { homedir, platform, tmpdir } from 'node:os'
import { join, relative } from 'node:path'
import { test as base } from '@e2e-dev/web'

export interface Backend {
  apiUrl: string
  userDataDir: string
  stderr: () => string
  restart: () => Promise<void>
}

export interface BroodApi {
  request: <Answer = unknown>(method: string, path: string, body?: unknown) => Promise<Answer>
  createProfile: (name?: string, color?: string) => Promise<void>
  createProject: (name: string) => Promise<void>
  createRepo: (name: string) => Promise<void>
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
  // projectsDir is the folder the tests make their projects in; brood itself keeps no projects folder.
  projectsDir: string
  legacyProjectsDir: string
  // The folder dialog the backend opens is answered with the path written here, and cancelled while nothing is.
  chosenFolder: string
  // The backend's git reads this as its global config, which signs commits as a test identity and nothing of the real machine's.
  gitConfig: string
}

// Stands in for osascript and zenity on the backend's PATH, so the native folder dialog never opens during a run.
const fakeFolderDialog = `#!/bin/sh
answer="$(dirname "$0")/../chosen-folder"
if [ -f "$answer" ]; then cat "$answer"; else echo "execution error: User canceled. (-128)" >&2; exit 1; fi
`

function requiredEnv(name: string): string {
  const value = process.env[name]
  if (!value) throw new Error(`${name} is not set: run the suite with \`make e2e\` from the repo root`)
  return value
}

const apiPort = requiredEnv('BROOD_E2E_API_PORT')
const backendBinary = requiredEnv('BROOD_E2E_BACKEND')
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

async function waitForStartup(apiUrl: string, backend: ChildProcess, stdout: () => string, stderr: () => string) {
  const deadline = Date.now() + 10_000
  while (Date.now() < deadline) {
    if (backend.exitCode !== null) throw new Error(`the backend exited with ${backend.exitCode}:\n${stderr()}`)
    try {
      if (stdout().includes('\n') && (await fetch(`${apiUrl}/api/health`)).ok) return
    } catch {}
    await new Promise((resolve) => setTimeout(resolve, 50))
  }
  throw new Error(`the backend never answered ${apiUrl}/api/health:\n${stderr()}`)
}

function assertBackendUsesSandbox(startupLine: string, sandbox: Sandbox) {
  const announced = /settings in (.+)$/m.exec(startupLine)
  if (announced?.[1] !== sandbox.userDataDir)
    throw new Error(`the backend is not using the sandbox ${sandbox.root}: it said "${startupLine.trim()}"`)
}

async function stopBackend(backend: ChildProcess) {
  if (backend.exitCode !== null || backend.signalCode !== null) return
  const exited = once(backend, 'exit')
  process.kill(-backend.pid!, 'SIGTERM')
  const killTimer = setTimeout(() => process.kill(-backend.pid!, 'SIGKILL'), 5_000)
  await exited
  clearTimeout(killTimer)
}

export const test = base.extend<{ sandbox: Sandbox; backend: Backend; api: BroodApi; disk: Disk }>({
  sandbox: async ({}, use) => {
    const root = await realpath(await mkdtemp(join(tmpdir(), 'brood-e2e-')))
    const sandbox = {
      root,
      userDataDir: join(root, 'userData'),
      projectsDir: join(root, 'projects'),
      legacyProjectsDir: join(root, 'legacy-projects'),
      chosenFolder: join(root, 'chosen-folder'),
      gitConfig: join(root, 'gitconfig'),
    }
    await mkdir(join(root, 'bin'))
    await mkdir(sandbox.projectsDir)
    await mkdir(sandbox.legacyProjectsDir)
    await writeFile(sandbox.gitConfig, '[user]\n\tname = Tester\n\temail = tester@example.com\n')
    for (const program of ['osascript', 'zenity']) {
      await writeFile(join(root, 'bin', program), fakeFolderDialog)
      await chmod(join(root, 'bin', program), 0o755)
    }
    assertInsideSandbox(root, sandbox.userDataDir)
    assertInsideSandbox(root, sandbox.projectsDir)
    assertInsideSandbox(root, sandbox.legacyProjectsDir)
    try {
      await use(sandbox)
    } finally {
      if (keepSandbox) console.log(`kept the sandbox at ${root}`)
      else await rm(root, { recursive: true, force: true })
    }
  },

  backend: [
    async ({ sandbox }, use) => {
      const apiUrl = `http://127.0.0.1:${apiPort}`
      let output = ''
      let process_: ChildProcess | undefined
      const start = async () => {
        let startupLine = ''
        process_ = spawn(backendBinary, [], {
          detached: true,
          stdio: ['ignore', 'pipe', 'pipe'],
          env: {
            PATH: `${join(sandbox.root, 'bin')}:${process.env.PATH}`,
            HOME: process.env.HOME,
            BROOD_PORT: apiPort,
            BROOD_WEB_ORIGINS: webOrigin,
            BROOD_USER_DATA_DIR: sandbox.userDataDir,
            BROOD_HOME: sandbox.legacyProjectsDir,
            GIT_CONFIG_GLOBAL: sandbox.gitConfig,
            GIT_CONFIG_NOSYSTEM: '1',
          },
        })
        process_.stdout!.on('data', (chunk: Buffer) => (startupLine += chunk.toString()))
        process_.stderr!.on('data', (chunk: Buffer) => (output += chunk.toString()))
        await waitForStartup(
          apiUrl,
          process_,
          () => startupLine,
          () => output,
        )
        assertBackendUsesSandbox(startupLine, sandbox)
      }
      try {
        await start()
        await use({
          apiUrl,
          userDataDir: sandbox.userDataDir,
          stderr: () => output,
          restart: async () => {
            await stopBackend(process_!)
            await start()
          },
        })
      } finally {
        if (process_) await stopBackend(process_)
      }
    },
    { auto: true },
  ],

  api: async ({ backend, sandbox }, use) => {
    const request = async <Answer>(method: string, path: string, body?: unknown): Promise<Answer> => {
      const response = await fetch(`${backend.apiUrl}${path}`, {
        method,
        headers: body === undefined ? undefined : { 'content-type': 'application/json' },
        body: body === undefined ? undefined : JSON.stringify(body),
      })
      const answer = await response.json()
      if (!response.ok) throw new Error(`${method} ${path} answered ${response.status}: ${answer.error}`)
      return answer as Answer
    }
    await use({
      request,
      createProfile: async (name = 'you', color = '#c084fc') => void (await request('POST', '/api/profiles', { name, color })),
      createProject: async (name) => void (await request('POST', '/api/projects', { name, parent: sandbox.projectsDir })),
      createRepo: async (name) => void (await request('POST', '/api/repos', { name })),
    })
  },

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
