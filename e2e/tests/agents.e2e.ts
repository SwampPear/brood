import { mkdir, writeFile } from 'node:fs/promises'
import { dirname, join } from 'node:path'
import { expect } from 'e2e'
import { test } from '../fixtures/brood.ts'

type Fixtures = Parameters<Parameters<typeof test>[1]>[0]

interface ToolResult {
  content: { type: 'text'; text: string }[]
  isError?: boolean
}

async function run(browser: Fixtures['browser'], line: string) {
  await browser.keyboard.type(line)
  await browser.keyboard.press('Enter')
}

async function waitForFile(disk: Fixtures['disk'], path: string) {
  const deadline = Date.now() + 10_000
  while (!(await disk.exists(path)) || (await disk.read(path)) === '') {
    if (Date.now() > deadline) throw new Error(`${path} never appeared`)
    await new Promise((resolve) => setTimeout(resolve, 100))
  }
  return disk.read(path)
}

async function writeInto(homeDir: string, files: Record<string, string>) {
  for (const [path, content] of Object.entries(files)) {
    const full = join(homeDir, 'p', path)
    await mkdir(dirname(full), { recursive: true })
    await writeFile(full, content)
  }
}

// What a shell brood opened was born with, read off the disk after the shell writes it there.
async function shellSays(app: Fixtures['app'], screen: Fixtures['screen'], browser: Fixtures['browser'], disk: Fixtures['disk'], variable: string) {
  await app.open('/')
  await screen.getByRole('button', 'New tab').click()
  await screen.getByRole('menuitem', 'Terminal').click()
  await screen.getByRole('tabpanel', 'Terminal').click()
  await run(browser, `printf '%s' "$${variable}" > ${variable}.txt`)
  return waitForFile(disk, `projects/p/${variable}.txt`)
}

async function callTool(url: string, name: string, args: Record<string, unknown>, origin?: string) {
  const response = await fetch(url, {
    method: 'POST',
    headers: { 'content-type': 'application/json', accept: 'application/json, text/event-stream', ...(origin && { origin }) },
    body: JSON.stringify({ jsonrpc: '2.0', id: 1, method: 'tools/call', params: { name, arguments: args } }),
  })
  return { status: response.status, result: response.ok ? ((await response.json()).result as ToolResult) : null }
}

test.beforeEach(async ({ api }) => {
  await api.createProfile('tester')
  await api.createProject('p')
  await api.createRepo('r')
})

test("a terminal's shell holds the brief: the profile, the project, its repos, skills and personas, and the routes", async ({
  app,
  screen,
  browser,
  disk,
  sandbox,
  backend,
}) => {
  await writeInto(sandbox.projectsDir, {
    '.tools/.skills/deploy/SKILL.md': '---\nname: deploy\ndescription: ship the site to production\n---\n',
    '.personas/editor/PERSONA.md': '---\ndescription: edits for clarity\n---\n',
  })
  const brief = await shellSays(app, screen, browser, disk, 'BROOD_BRIEF')

  expect(brief).toMatch(/^You are running in a terminal inside brood/)
  expect(brief).toContain('  profile  tester')
  expect(brief).toMatch(/  project  p — .*\/projects\/p\n/)
  expect(brief).toMatch(/  repo r .*\/projects\/p\/\.repos\/r\n/)
  expect(brief).toContain('  deploy  ship the site to production')
  expect(brief).toContain('  editor  edits for clarity')
  expect(brief).toContain(`The app's backend is at ${backend.apiUrl}`)
  expect(brief).not.toContain("Brood's own tools reach you over MCP")
})

test("a branch cut the way the brief says gets a worktree of its own beside the repo, and the repo's checkout stays on its branch", async ({
  app,
  screen,
  browser,
  api,
  disk,
}) => {
  const brief = await shellSays(app, screen, browser, disk, 'BROOD_BRIEF')
  await api.request('POST', '/api/repos', { name: 'api', git: 'local' })
  const command = brief.split('\n').find((line) => line.startsWith('  git -C '))
  if (!command) throw new Error('the brief gives no command to cut a branch with')

  await run(browser, command.replaceAll('<repo>', 'api').replaceAll('<branch>', 'feature/login').replaceAll('<folder>', 'feature-login').trim())

  await screen.getByRole('treeitem', 'api', { exact: true }).click()
  await expect(screen.getByRole('treeitem', 'feature/login', { exact: true })).toBeVisible()
  expect(await disk.exists('projects/p/.brood/worktrees/api/feature-login/.git')).toBe(true)
  expect(await disk.read('projects/p/.repos/api/.git/HEAD')).toBe('ref: refs/heads/main\n')
})

test('an agent whose line the profile wrote is handed the brief in its shell', async ({ app, screen, api, disk }) => {
  await api.request('PUT', '/api/profiles', { from: 'tester', agentCommands: { codex: `printf '%s' "$BROOD_BRIEF_TOML" > toml.txt` } })
  await app.open('/')
  await screen.getByRole('button', 'New tab').click()
  await screen.getByRole('menuitem', 'Codex').click()

  const brief = JSON.parse(await waitForFile(disk, 'projects/p/toml.txt'))
  expect(brief).toMatch(/^You are running in a terminal inside brood/)
  expect(brief).toContain('  repo r ')
})

test("brood's tools, reached the way a launched agent reaches them, change a repo and the sidebar follows", async ({
  app,
  screen,
  browser,
  disk,
}) => {
  const url = await shellSays(app, screen, browser, disk, 'BROOD_MCP_URL')
  await screen.getByRole('treeitem', 'r').click()

  const written = await callTool(url, 'write_doc', { root: 'repo:r', path: 'notes/from-an-agent.md', text: '# written by an agent\n' })
  expect(written.result?.isError).toBeFalsy()
  await screen.getByRole('treeitem', 'notes').click()
  await expect(screen.getByRole('treeitem', 'from-an-agent.md')).toBeVisible()
  expect(await disk.read('projects/p/.repos/r/notes/from-an-agent.md')).toBe('# written by an agent\n')

  const edited = await callTool(url, 'edit_doc', { root: 'repo:r', path: 'notes/from-an-agent.md', find: 'an agent', replace: 'brood' })
  expect(edited.result?.content[0].text).toBe('edited notes/from-an-agent.md')
  expect(await disk.read('projects/p/.repos/r/notes/from-an-agent.md')).toBe('# written by brood\n')

  const denied = await callTool(url, 'api', { method: 'DELETE', route: '/api/repos', params: { name: 'r' } })
  expect(denied.result?.isError).toBe(true)
  expect(denied.result?.content[0].text).toContain('is not a route you can call')
  expect(await disk.exists('projects/p/.repos/r/README.md')).toBe(true)
})

test("brood's tools refuse a page and a wrong token", async ({ app, screen, browser, disk }) => {
  const url = await shellSays(app, screen, browser, disk, 'BROOD_MCP_URL')
  const fromAPage = await callTool(url, 'list_tree', {}, 'http://evil.test')
  expect(fromAPage.status).toBe(403)
  const wrongToken = await callTool(url.replace(/\/mcp\/[^/]+\//, '/mcp/guessed/'), 'list_tree', {})
  expect(wrongToken.status).toBe(404)
  const listed = await callTool(url, 'list_tree', {})
  expect(listed.result?.content[0].text).toContain('repo:r\n  README.md')
})

test("an agent's tools stay on its own project after the app opens another", async ({ app, screen, browser, disk, api }) => {
  const url = await shellSays(app, screen, browser, disk, 'BROOD_MCP_URL')
  await api.createProject('q')
  await api.createRepo('r')

  const written = await callTool(url, 'write_doc', { root: 'repo:r', path: 'mine.md', text: 'for p' })
  expect(written.result?.isError).toBeFalsy()
  expect(await disk.read('projects/p/.repos/r/mine.md')).toBe('for p')
  expect(await disk.exists('projects/q/.repos/r/mine.md')).toBe(false)
})

async function a2a(url: string, method: string, route: string, body?: unknown, origin?: string) {
  const response = await fetch(url + route, {
    method,
    headers: { 'content-type': 'application/json', ...(origin && { origin }) },
    body: body === undefined ? undefined : JSON.stringify(body),
  })
  const answer = (await response.json()) as { said?: string; error?: string }
  return { status: response.status, said: answer.said ?? answer.error ?? '' }
}

test('agents on lines of their own reach each other by their routes, named for their models, and a dispute between them lands in the project', async ({
  app,
  screen,
  api,
  disk,
}) => {
  await api.request('PUT', '/api/profiles', {
    from: 'tester',
    agentCommands: { claude: `printf '%s' "$BROOD_A2A_URL" > claude-a2a.txt`, codex: `printf '%s' "$BROOD_A2A_URL" > codex-a2a.txt` },
  })
  await app.open('/')
  await screen.getByRole('button', 'New tab').click()
  await screen.getByRole('menuitem', 'Claude Code').click()
  const claude = await waitForFile(disk, 'projects/p/claude-a2a.txt')
  await screen.getByRole('button', 'New tab').click()
  await screen.getByRole('menuitem', 'Codex').click()
  const codex = await waitForFile(disk, 'projects/p/codex-a2a.txt')

  expect((await a2a(claude, 'POST', '/hello', { model: 'Claude Opus 5.5' })).said).toMatch(/^You are claude-opus-5\.5#\d+\.$/)
  const listed = (await a2a(codex, 'GET', '/agents')).said
  const claudeName = listed.match(/claude-opus-5\.5#\d+/)?.[0] ?? ''
  const codexName = listed.match(/codex#\d+/)?.[0] ?? ''
  expect(claudeName).not.toBe('')
  expect(codexName).not.toBe('')

  expect((await a2a(claude, 'POST', '/send', { to: codexName, text: 'I have notes/sync.md' })).said).toMatch(/^sent m\d+/)
  expect((await a2a(codex, 'GET', '/inbox')).said).toContain(`from ${claudeName} to ${codexName}:\nI have notes/sync.md`)

  const raised = await a2a(codex, 'POST', '/disputes', { title: 'Who has sync', position: 'I do', parties: [claudeName] })
  expect(raised.status).toBe(200)
  const path = raised.said.split('kept in ')[1]
  expect(await disk.read(`projects/p/${path}`)).toContain('Who has sync')
  expect((await a2a(claude, 'GET', '/inbox')).said).toContain(`from ${codexName}:\nWho has sync`)
})

test('the routes to the other agents refuse a page, a wrong token and a plain shell', async ({ app, screen, browser, disk }) => {
  const plain = await shellSays(app, screen, browser, disk, 'BROOD_A2A_URL')
  expect((await a2a(plain, 'GET', '/agents', undefined, 'http://evil.test')).status).toBe(403)
  expect((await a2a(plain.replace(/\/a2a\/[^/]+\//, '/a2a/guessed/'), 'GET', '/agents')).status).toBe(404)
  const fromAPlainShell = await a2a(plain, 'GET', '/agents')
  expect(fromAPlainShell.status).toBe(400)
  expect(fromAPlainShell.said).toContain("not one of brood's agents")
})
