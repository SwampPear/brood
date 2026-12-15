import { writeFile } from 'node:fs/promises'
import { join } from 'node:path'
import { expect } from 'e2e'
import { test } from '../fixtures/brood.ts'
import { callTool, type Fixtures, row, seedProfiles, seedProject, waitForFile } from '../fixtures/helpers.ts'

const TIDY = '---\nterminalAgent: claude\n---\n\nTidy the notes.\n'

// Claude's line stands in for an agent: it writes down its task and where its tools are, then waits as an agent does.
const standIn = `printf '%s' "$BROOD_TASK" > task.txt; printf '%s' "$BROOD_MCP_URL" > url.txt; sleep 60`

async function openAgent({ app, screen, daemon, sandbox }: Pick<Fixtures, 'app' | 'screen' | 'daemon' | 'sandbox'>, line = standIn) {
  await seedProfiles({ daemon, sandbox }, [{ name: 'Personal', color: '#818cf8', terminalAgentCommands: { claude: line } }])
  const folder = await seedProject({ daemon, sandbox }, 'handbook', { 'agents/tidy.md': TIDY, 'agents/broken.md': 'Tidy.\n' })
  await app.open('/')
  await row(screen, 'agents').click()
  await row(screen, 'tidy').click()
  return folder
}

test("an agent is run from its file, and the note it hands off is shown there", async ({ app, screen, daemon, sandbox, disk }) => {
  await openAgent({ app, screen, daemon, sandbox })
  const bar = screen.getByRole('region', 'Agent tidy')
  await bar.getByRole('button', 'Run').click()
  await expect(bar.getByText(/^running, started/)).toBeVisible()
  expect(await waitForFile(disk, 'projects/handbook/task.txt')).toBe('Tidy the notes.')

  const url = await waitForFile(disk, 'projects/handbook/url.txt')
  expect((await callTool(url, 'hand_off', { note: 'Tidied three notes.' })).said).toContain('Handed off')
  await expect(bar.getByText('Tidied three notes.')).toBeVisible()
  await expect(bar.getByText(/^ended, started/)).toBeVisible()
  await expect(bar.getByRole('button', 'Run')).toBeEnabled()
})

test("closing a run's terminal leaves it running, and Stop ends it", async ({ app, screen, daemon, sandbox }) => {
  await openAgent({ app, screen, daemon, sandbox })
  const bar = screen.getByRole('region', 'Agent tidy')
  await bar.getByRole('button', 'Run').click()
  await bar.getByRole('button', 'Open terminal').click()
  await screen.getByRole('button', 'Close tidy').last().click()
  await expect(bar.getByText(/^running, started/)).toBeVisible()
  await bar.getByRole('button', 'Stop').click()
  await expect(bar.getByText(/^ended, started/)).toBeVisible()
})

test('a file that cannot run says why until it is mended', async ({ app, screen, daemon, sandbox }) => {
  const folder = await openAgent({ app, screen, daemon, sandbox })
  await row(screen, 'broken').click()
  const bar = screen.getByRole('region', 'Agent broken')
  await expect(bar.getByRole('alert')).toContainText('It has no frontmatter')
  await expect(bar.getByRole('button', 'Run')).toBeDisabled()
  await writeFile(join(folder, 'agents/broken.md'), TIDY)
  await expect(bar.getByRole('button', 'Run')).toBeEnabled()
})

test('an agent that exits with an error says so over its file', async ({ app, screen, daemon, sandbox }) => {
  await openAgent({ app, screen, daemon, sandbox }, 'sh -c "exit 3"')
  const bar = screen.getByRole('region', 'Agent tidy')
  await bar.getByRole('button', 'Run').click()
  await expect(bar.getByRole('alert')).toContainText('The agent exited with status 3.')
})
