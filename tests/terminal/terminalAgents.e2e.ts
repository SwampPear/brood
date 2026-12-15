import { expect } from 'e2e'
import { test } from '../fixtures/brood.ts'
import { type Fixtures, openNewTab, seedProfiles, seedProject, waitForFile } from '../fixtures/helpers.ts'

// No test starts a real agent: each line writes down what the agent would have been given.
const seedLines = (fixtures: Pick<Fixtures, 'daemon' | 'sandbox'>, terminalAgentCommands: Record<string, string>) =>
  seedProfiles(fixtures, [{ name: 'Personal', color: '#818cf8', terminalAgentCommands }])

async function callTool(url: string, name: string, args: Record<string, unknown>, origin?: string) {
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

async function openSettings(screen: Fixtures['screen']) {
  await screen.getByRole('button', 'Profiles').click()
  await screen.getByRole('menuitem', 'Profile Settings').click()
}

test("an agent opens in a tab of its own name, on the profile's line, with the brief in its shell", async ({
  app,
  screen,
  browser,
  daemon,
  sandbox,
  disk,
}) => {
  await seedLines({ daemon, sandbox }, { codex: `printf '%s' "$BROOD_BRIEF_TOML" > brief.txt` })
  await seedProject({ daemon, sandbox }, 'handbook', {
    '.tools/.skills/deploy/SKILL.md': '---\ndescription: ship the site\n---\n',
  })
  await app.open('/')
  await openNewTab(screen, 'Codex')
  await expect(screen.getByRole('tab', 'Codex')).toHaveAttribute('aria-selected', 'true')
  const brief = JSON.parse(await waitForFile(disk, 'projects/handbook/brief.txt'))
  expect(brief).toMatch(/^You are running in a terminal inside brood/)
  expect(brief).toContain('  profile  Personal')
  expect(brief).toContain('  deploy  ship the site')
  expect(brief).toContain(`The app's daemon is at ${daemon.apiUrl}`)

  await browser.reload()
  await expect(screen.getByRole('tab', 'Codex')).toHaveAttribute('aria-selected', 'true')
})

test('two agents reach each other through the tools they were given, and no page can', async ({ app, screen, daemon, sandbox, disk }) => {
  await seedLines(
    { daemon, sandbox },
    {
      claude: `printf '%s' "$BROOD_MCP_URL" > claude.txt`,
      codex: `printf '%s' "$BROOD_MCP_URL" > codex.txt`,
    },
  )
  await seedProject({ daemon, sandbox }, 'handbook')
  await app.open('/')
  await openNewTab(screen, 'Claude Code')
  const claude = await waitForFile(disk, 'projects/handbook/claude.txt')
  await openNewTab(screen, 'Codex')
  const codex = await waitForFile(disk, 'projects/handbook/codex.txt')

  expect((await callTool(claude, 'a2a_hello', { model: 'Opus 5.5' })).said).toBe('You are opus-5.5#1.')
  expect(
    (
      await callTool(claude, 'a2a_send', {
        to: 'codex#2',
        text: 'I have notes/sync.md',
      })
    ).said,
  ).toMatch(/^sent m1 /)
  expect((await callTool(codex, 'a2a_inbox', {})).said).toContain('from opus-5.5#1 to codex#2:\nI have notes/sync.md')
  expect((await callTool(codex, 'a2a_agents', {}, 'http://evil.test')).status).toBe(403)
})

test('a line written in the settings is saved, opens the agent, and is cleared back to the default', async ({
  app,
  screen,
  daemon,
  sandbox,
  disk,
}) => {
  await seedLines({ daemon, sandbox }, {})
  await seedProject({ daemon, sandbox }, 'handbook')
  await app.open('/')
  await openSettings(screen)
  await expect(screen.getByRole('textbox', 'Muse Code')).toHaveValue(/^muse --yolo /)
  await screen.getByRole('textbox', 'Muse Code').fill('echo mine > muse.txt')
  await screen.getByRole('checkbox', 'Nudge Codex').click()
  await screen.getByRole('button', 'Save').click()
  await expect(screen.getByRole('button', 'Save')).toBeDisabled()
  const saved = async () => JSON.parse(await disk.read('userData/config.json')).profiles[0]
  expect(await saved()).toMatchObject({
    terminalAgentCommands: { muse: 'echo mine > muse.txt' },
    nudges: { codex: false },
  })

  await openNewTab(screen, 'Muse Code')
  expect(await waitForFile(disk, 'projects/handbook/muse.txt')).toBe('mine\n')

  await openSettings(screen)
  await screen.getByRole('textbox', 'Muse Code').fill('')
  await screen.getByRole('button', 'Save').click()
  await expect(screen.getByRole('button', 'Save')).toBeDisabled()
  expect((await saved()).terminalAgentCommands).toEqual({})
  await expect(screen.getByRole('textbox', 'Muse Code')).toHaveValue(/^muse --yolo /)
})

test("a terminal's tab says whether its program is idle, working, or waiting for the person", async ({ app, screen, browser, daemon, sandbox }) => {
  await seedLines({ daemon, sandbox }, { claude: `sleep 1; printf '\\a'; read; while true; do printf x; sleep 0.1; done` })
  await seedProject({ daemon, sandbox }, 'handbook')
  await app.open('/')
  const tab = screen.getByRole('tab', 'Claude Code')
  await openNewTab(screen, 'Terminal')
  await expect(screen.getByRole('tab', 'Terminal').getByRole('img', 'idle')).toBeVisible()
  await openNewTab(screen, 'Claude Code')
  await expect(tab.getByRole('img', 'waiting')).toBeVisible()
  await screen.getByRole('tabpanel', 'Claude Code').click()
  await browser.keyboard.press('Enter')
  await expect(tab.getByRole('img', 'working')).toBeVisible()
})
