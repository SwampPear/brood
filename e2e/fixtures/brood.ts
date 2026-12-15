import { spawn, type ChildProcess } from 'node:child_process'
import { once } from 'node:events'
import { chmod, mkdir, mkdtemp, readdir, readFile, realpath, rm, stat, writeFile } from 'node:fs/promises'
import { createServer } from 'node:http'
import type { AddressInfo } from 'node:net'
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
  // The folder dialog the backend opens is answered with the path written here, and cancelled while nothing is.
  chosenFolder: string
  // The backend's git reads this as its global config, which signs commits as a test identity and nothing of the real machine's.
  gitConfig: string
}

// Stands in for GitHub: the one token it takes is gitHub.token, whose account is octotester, and its one repo is o/r.
export interface GitHub {
  apiUrl: string
  token: string
  openPullRequest: (title: string) => void
  openIssue: (title: string) => void
  // Refuses the token from now on, and takes a new one, which gitHub.token then is.
  replaceToken: () => void
  // How many times o/r has been read, so a test knows a trigger's first poll is over before it opens anything.
  polls: () => number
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
const builtinExtensionsDir = requiredEnv('BROOD_E2E_BUILTIN_EXTENSIONS')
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
  if (announced?.[1] !== sandbox.userDataDir) throw new Error(`the backend is not using the sandbox ${sandbox.root}: it said "${startupLine.trim()}"`)
}

async function stopBackend(backend: ChildProcess) {
  if (backend.exitCode !== null || backend.signalCode !== null) return
  const exited = once(backend, 'exit')
  process.kill(-backend.pid!, 'SIGTERM')
  const killTimer = setTimeout(() => process.kill(-backend.pid!, 'SIGKILL'), 5_000)
  await exited
  clearTimeout(killTimer)
}

export const test = base.extend<{ sandbox: Sandbox; gitHub: GitHub; backend: Backend; api: BroodApi; disk: Disk }>({
  sandbox: async ({}, use) => {
    const root = await realpath(await mkdtemp(join(tmpdir(), 'brood-e2e-')))
    const sandbox = {
      root,
      userDataDir: join(root, 'userData'),
      projectsDir: join(root, 'projects'),
      chosenFolder: join(root, 'chosen-folder'),
      gitConfig: join(root, 'gitconfig'),
    }
    await mkdir(join(root, 'bin'))
    await mkdir(sandbox.projectsDir)
    await writeFile(sandbox.gitConfig, '[user]\n\tname = Tester\n\temail = tester@example.com\n')
    for (const program of ['osascript', 'zenity']) {
      await writeFile(join(root, 'bin', program), fakeFolderDialog)
      await chmod(join(root, 'bin', program), 0o755)
    }
    assertInsideSandbox(root, sandbox.userDataDir)
    assertInsideSandbox(root, sandbox.projectsDir)
    try {
      await use(sandbox)
    } finally {
      if (keepSandbox) console.log(`kept the sandbox at ${root}`)
      else await rm(root, { recursive: true, force: true })
    }
  },

  gitHub: async ({}, use) => {
    let token = 'fake-github-token'
    // GitHub numbers pull requests and issues together, and lists both as issues, a pull request with a pull_request of its own.
    const opened: { number: number; pull_request?: object }[] = []
    let polls = 0
    const server = createServer((request, response) => {
      const answer = (status: number, body: unknown) => response.writeHead(status, { 'content-type': 'application/json' }).end(JSON.stringify(body))
      if (request.headers.authorization !== `Bearer ${token}`) return answer(401, { message: 'Bad credentials' })
      if (request.url === '/user') return answer(200, { login: 'octotester' })
      const list = /^\/repos\/o\/r\/(pulls|issues)\?/.exec(request.url!)?.[1]
      if (!list) return answer(404, { message: 'Not Found' })
      polls++
      answer(200, list === 'issues' ? opened : opened.filter((one) => one.pull_request))
    })
    server.listen(0, '127.0.0.1')
    await once(server, 'listening')
    try {
      await use({
        apiUrl: `http://127.0.0.1:${(server.address() as AddressInfo).port}`,
        get token() {
          return token
        },
        replaceToken: () => {
          token += '-replaced'
        },
        openPullRequest: (title) => {
          const number = opened.length + 1
          const url = `https://github.com/o/r/pull/${number}?${title}`
          opened.unshift({ number, title, body: title, head: { ref: title }, html_url: url, pull_request: { html_url: url } })
        },
        openIssue: (title) => {
          const number = opened.length + 1
          opened.unshift({ number, title, body: title, html_url: `https://github.com/o/r/issues/${number}?${title}` })
        },
        polls: () => polls,
      })
    } finally {
      server.closeAllConnections()
      server.close()
    }
  },

  backend: [
    async ({ sandbox, gitHub }, use) => {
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
            BROOD_CLAUDE_STATE_FILE: join(sandbox.root, 'claude.json'),
            BROOD_BUILTIN_EXTENSIONS_DIR: builtinExtensionsDir,
            BROOD_GITHUB_API_URL: gitHub.apiUrl,
            BROOD_CONNECTOR_POLL_EVERY: '1s',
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
