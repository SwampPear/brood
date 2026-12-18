import { writeFile } from 'node:fs/promises'
import { join } from 'node:path'
import { expect } from 'e2e'
import { test } from '../fixtures/brood.ts'
import { callTool, type Fixtures, row, seedProfiles, seedProject, waitForFile } from '../fixtures/helpers.ts'

const agent = (task: string) => `---\nterminalAgent: claude\n---\n\n${task}\n`

const CHAIN = `---
active: false
nodes:
  go: {trigger: manual}
  review: {after: [go], agent: reviewer}
  fix: {after: [review], agent: fixer} # once reviewed
---
`

// Claude's line stands in for an agent: it writes down its task and where its tools are under the first word of its task, then waits as an agent does.
const standIn = `name=\${BROOD_TASK%%[ .]*}; printf '%s' "$BROOD_TASK" > "$name.task"; printf '%s' "$BROOD_MCP_URL" > "$name.url"; sleep 60`

async function openAutomation({ app, screen, daemon, sandbox }: Pick<Fixtures, 'app' | 'screen' | 'daemon' | 'sandbox'>, line = standIn) {
  await seedProfiles({ daemon, sandbox }, [{ name: 'Personal', color: '#818cf8', terminalAgentCommands: { claude: line } }])
  const folder = await seedProject({ daemon, sandbox }, 'handbook', {
    'agents/reviewer.md': agent('Review it.'),
    'agents/fixer.md': agent('Fix it.'),
    'automations/chain.md': CHAIN,
    'plan.md': '# Plan\n',
  })
  await app.open('/')
  await row(screen, 'chain').click()
  return { folder, page: screen.getByRole('region', 'Automation chain') }
}

test('an automation runs its steps in order, each told what the one before handed off', async ({ app, screen, daemon, sandbox, disk }) => {
  const { page } = await openAutomation({ app, screen, daemon, sandbox })
  await expect(page.getByRole('group', 'review node')).toContainText('reviewer')
  await page.getByRole('button', 'Run').click()
  await expect(page.getByRole('group', 'review node, running')).toBeVisible()
  await expect(page.getByRole('group', 'fix node, pending')).toBeVisible()

  const url = await waitForFile(disk, 'projects/handbook/Review.url')
  await callTool(url, 'hand_off', { note: 'Two bugs.' })
  expect(await waitForFile(disk, 'projects/handbook/Fix.task')).toContain('### What review handed off\n\nTwo bugs.')
  await page.getByRole('button', 'Terminal Agents').click()
  const agents = page.getByRole('region', 'Terminal Agents')
  await expect(agents.getByRole('tab', 'fix')).toHaveAttribute('aria-selected', 'true')
  await agents.getByRole('tab', 'review').click()
  await expect(agents.getByLabel('review handed off')).toContainText('Two bugs.')
  await page.getByRole('button', 'Terminal Agents').click()

  await callTool(await waitForFile(disk, 'projects/handbook/Fix.url'), 'hand_off', { note: 'Fixed.' })
  await expect(page.getByText(/^ended, started/)).toBeVisible()
  await expect(page.getByRole('group', 'fix node, ended')).toBeVisible()
  await expect(page.getByRole('button', 'Run')).toBeEnabled()
})

test("a step's terminal is watched on the automation's page, and Stop ends it and skips the rest", async ({ app, screen, daemon, sandbox }) => {
  const { page } = await openAutomation({ app, screen, daemon, sandbox })
  await page.getByRole('button', 'Run').click()
  await page.getByRole('button', 'Terminal Agents').click()
  await expect(page.getByRole('tabpanel', 'review terminal agent')).toBeVisible()
  await page.getByRole('button', 'Stop').click()
  await page.getByRole('button', 'Terminal Agents').click()
  await expect(page.getByRole('group', 'fix node, skipped')).toBeVisible()
  await expect(page.getByText(/^ended, started/)).toBeVisible()
})

test('a step that fails says why and skips those after it', async ({ app, screen, daemon, sandbox }) => {
  const { page } = await openAutomation({ app, screen, daemon, sandbox }, 'sh -c "exit 3"')
  await page.getByRole('button', 'Run').click()
  await expect(page.getByRole('group', 'fix node, skipped')).toBeVisible()
  await page.getByRole('button', 'Terminal Agents').click()
  await expect(page.getByRole('region', 'Terminal Agents').getByRole('alert')).toContainText('The agent exited with status 3.')
})

test('an automation that cannot run says why until its agent is back', async ({ app, screen, daemon, sandbox }) => {
  const { folder, page } = await openAutomation({ app, screen, daemon, sandbox })
  await writeFile(join(folder, 'agents/fixer.md'), 'Fix it.\n')
  await expect(page.getByRole('alert')).toContainText('Its step "fix" runs "fixer", which cannot run.')
  await expect(page.getByRole('button', 'Run')).toBeDisabled()
  await writeFile(join(folder, 'agents/fixer.md'), agent('Fix it.'))
  await expect(page.getByRole('button', 'Run')).toBeEnabled()
})

test('Active is written to the file and changes nothing else in it', async ({ app, screen, daemon, sandbox, disk }) => {
  const { page } = await openAutomation({ app, screen, daemon, sandbox })
  await expect(page.getByRole('switch', 'Active')).toHaveAttribute('aria-checked', 'false')
  await page.getByRole('switch', 'Active').click()
  await expect(page.getByRole('switch', 'Active')).toHaveAttribute('aria-checked', 'true')
  await expect.poll(() => disk.read('projects/handbook/automations/chain.md')).toBe(CHAIN.replace('active: false', 'active: true'))
})

test('the automations are listed apart from the files, and a new one is a file at once', async ({ app, screen, daemon, sandbox, disk }) => {
  await openAutomation({ app, screen, daemon, sandbox })
  const list = screen.getByRole('tree', 'Automations')
  await expect(list.getByRole('treeitem', 'chain')).toHaveAttribute('aria-selected', 'true')
  await expect(screen.getByRole('tree', 'Files').getByRole('treeitem', 'automations')).toHaveCount(0)
  await screen.getByRole('button', 'New Automation').click()
  const page = screen.getByRole('region', 'Automation Untitled')
  await expect(page.getByRole('button', 'Run')).toBeDisabled()
  await expect(page.getByRole('alert')).toHaveCount(0)
  expect(await disk.read('projects/handbook/automations/Untitled.md')).toBe('---\nactive: false\nnodes: {}\n---\n')
})

test('an automation offers its diagram and its terminal agents, never its file as text', async ({ app, screen, daemon, sandbox }) => {
  const { page } = await openAutomation({ app, screen, daemon, sandbox })
  await expect(page.getByRole('figure', 'Diagram')).toBeVisible()
  await expect(page.getByRole('button', 'Terminal Agents')).toBeVisible()
  await expect(page.getByRole('button', 'Show as text')).toHaveCount(0)
  await expect(page.getByLabel('File')).toHaveCount(0)
})

test('a file that does not read as nodes shows why instead of a diagram, until it is mended on disk', async ({ app, screen, daemon, sandbox }) => {
  const { folder, page } = await openAutomation({ app, screen, daemon, sandbox })
  await writeFile(join(folder, 'automations/chain.md'), '---\nnodes: [a]\n---\n')
  await expect(page.getByRole('alert')).toContainText('Its frontmatter does not read')
  await expect(page.getByRole('figure', 'Diagram')).toHaveCount(0)
  await expect(page.getByLabel('File')).toHaveCount(0)
  await writeFile(join(folder, 'automations/chain.md'), CHAIN)
  await expect(page.getByRole('figure', 'Diagram')).toBeVisible()
  await expect(page.getByRole('alert')).toHaveCount(0)
})

test("the automation's top bar lines up with the Terminal Agents panel under it", async ({ app, screen, daemon, sandbox }) => {
  const { page } = await openAutomation({ app, screen, daemon, sandbox })
  await page.getByRole('button', 'Terminal Agents').click()
  const panel = (await page.getByRole('region', 'Terminal Agents').boundingBox())!
  const name = (await page.getByLabel('Automation name').boundingBox())!
  const remove = (await page.getByRole('button', 'Delete Automation').boundingBox())!
  expect(Math.abs(name.x - panel.x)).toBeLessThanOrEqual(4)
  expect(remove.x + remove.width).toBe(panel.x + panel.width)
})
