import { expect } from 'e2e'
import { rm, writeFile } from 'node:fs/promises'
import { join } from 'node:path'
import { test } from '../fixtures/brood.ts'

const getConfig = async (apiUrl: string) => (await fetch(`${apiUrl}/api/config`)).json()

test('a fresh user data folder serves the empty config', async ({ daemon }) => {
  expect(await getConfig(daemon.apiUrl)).toEqual({
    profile: null,
    openProfiles: {},
    profiles: [],
    openProject: null,
    projectFolders: [],
    openWorktrees: {},
    repos: {},
  })
})

test('a saved config is read as it is and its profiles get their defaults', async ({ daemon, sandbox }) => {
  await writeFile(
    join(sandbox.userDataDir, 'config.json'),
    JSON.stringify({
      profile: 'you',
      profiles: [{ name: 'you', color: '#c084fc', terminalAgentCommands: { claude: 'claude --x', nope: 'x' }, nudges: { claude: false, codex: true } }],
      projectFolders: ['/p/handbook'],
      openProject: '/p/handbook',
    }),
  )
  await daemon.restart()
  const config = await getConfig(daemon.apiUrl)
  expect(config.profile).toBe('you')
  expect(config.openProject).toBe('/p/handbook')
  expect(config.projectFolders).toEqual(['/p/handbook'])
  expect(config.profiles).toEqual([
    {
      name: 'you',
      color: '#c084fc',
      theme: 'sand',
      terminalAgentCommands: { claude: 'claude --x' },
      nudges: { claude: false },
      sleepAfterDays: 14,
    },
  ])
})

test('the agent command lines v0.2.0 saved are served, and kept on disk under their new name', async ({ daemon, sandbox, disk }) => {
  await writeFile(
    join(sandbox.userDataDir, 'config.json'),
    JSON.stringify({ profile: 'you', profiles: [{ name: 'you', color: '#c084fc', agentCommands: { claude: 'claude --x' } }] }),
  )
  await daemon.restart()
  expect((await getConfig(daemon.apiUrl)).profiles[0].terminalAgentCommands).toEqual({ claude: 'claude --x' })
  const changed = await fetch(`${daemon.apiUrl}/api/profiles/you`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ color: '#112233' }),
  })
  expect(changed.status).toBe(200)
  const [saved] = (await disk.readJson<{ profiles: Record<string, unknown>[] }>('userData/config.json')).profiles
  expect(saved.color).toBe('#112233')
  expect(saved.terminalAgentCommands).toEqual({ claude: 'claude --x' })
  expect(saved).not.toHaveProperty('agentCommands')
})

test('a chosen profile that no longer exists is cleared', async ({ daemon, sandbox }) => {
  await writeFile(join(sandbox.userDataDir, 'config.json'), JSON.stringify({ profile: 'gone', profiles: [{ name: 'you', color: '#fff' }] }))
  await daemon.restart()
  expect((await getConfig(daemon.apiUrl)).profile).toBeNull()
})

test('a config that will not parse is set aside and the defaults are served', async ({ daemon, sandbox, disk }) => {
  await writeFile(join(sandbox.userDataDir, 'config.json'), '{ not json')
  await daemon.restart()
  expect((await getConfig(daemon.apiUrl)).profiles).toEqual([])
  expect(await disk.exists('userData/config.json')).toBe(false)
  expect(await disk.read('userData/config.json.malformed')).toBe('{ not json')
  expect(daemon.stderr()).toContain('could not read its config')
})

test('the daemon makes its user data folder when it is missing', async ({ daemon, sandbox, disk }) => {
  await rm(sandbox.userDataDir, { recursive: true })
  await daemon.restart()
  expect(await disk.exists('userData')).toBe(true)
  expect((await getConfig(daemon.apiUrl)).profile).toBeNull()
})
