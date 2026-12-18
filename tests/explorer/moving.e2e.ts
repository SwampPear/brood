import { expect } from 'e2e'
import { test } from '../fixtures/brood.ts'
import { type Fixtures, row, seedProfiles, seedProject } from '../fixtures/helpers.ts'

const files = {
  'notes.md': '# notes',
  'plan/ideas.md': 'x',
  '.repos/site/README.md': 'x',
}

type Element = ReturnType<typeof row>

async function drag(browser: Fixtures['browser'], from: Element, to: Element) {
  const start = (await from.boundingBox())!
  const end = (await to.boundingBox())!
  await browser.mouse.move(start.x + start.width / 2, start.y + start.height / 2)
  await browser.mouse.down()
  for (let step = 1; step <= 5; step++)
    await browser.mouse.move(
      start.x + start.width / 2 + ((end.x - start.x) * step) / 5,
      start.y + start.height / 2 + ((end.y - start.y) * step) / 5,
    )
  await browser.mouse.up()
}

test('a file dragged onto a folder moves into it, and its open tab follows it', async ({ app, screen, browser, daemon, sandbox, disk }) => {
  await seedProject({ daemon, sandbox }, 'handbook', files)
  await app.open('/')
  await row(screen, 'notes').click()
  await expect(screen.getByRole('tab', 'notes')).toHaveAttribute('aria-selected', 'true')
  await drag(browser, row(screen, 'notes'), row(screen, 'plan'))
  await expect.poll(() => disk.exists('projects/handbook/plan/notes.md')).toBe(true)
  expect(await disk.exists('projects/handbook/notes.md')).toBe(false)
  await expect(row(screen, 'plan')).toHaveAttribute('aria-expanded', 'true')
  await expect(screen.getByRole('tab', 'notes')).toHaveAttribute('aria-selected', 'true')
})

test('a file dragged into another root stays where it is, and says why', async ({ app, screen, browser, daemon, sandbox, disk }) => {
  await seedProject({ daemon, sandbox }, 'handbook', files)
  await app.open('/')
  await drag(browser, row(screen, 'notes'), row(screen, 'README'))
  await expect(screen.getByText('A file moves only within the project or repo it is in.')).toBeVisible()
  expect(await disk.exists('projects/handbook/notes.md')).toBe(true)
})

test('an agent dragged onto a folder of agents moves into it', async ({ app, screen, browser, daemon, sandbox, disk }) => {
  await seedProject({ daemon, sandbox }, 'handbook', {
    'agents/tidy.md': '---\nterminalAgent: claude\n---\n',
    'agents/ops/sweep.md': '---\nterminalAgent: claude\n---\n',
  })
  await app.open('/')
  const agents = screen.getByRole('tree', 'Agents')
  await drag(browser, agents.getByRole('treeitem', 'tidy'), agents.getByRole('treeitem', 'ops'))
  await expect.poll(() => disk.exists('projects/handbook/agents/ops/tidy.md')).toBe(true)
  await expect(agents.getByRole('treeitem', 'tidy')).toBeVisible()
})

test('what was just typed in a file goes with it when it is dragged away at once', async ({ app, screen, browser, daemon, sandbox, disk }) => {
  await seedProject({ daemon, sandbox }, 'handbook', { 'notes.md': 'start', 'plan/ideas.md': 'x' })
  await app.open('/')
  await row(screen, 'notes').click()
  await screen.getByText('start').click()
  const editor = screen.getByRole('textbox', 'Editor content')
  await editor.press('End')
  for (const key of ['Space', 'a', 'n', 'd']) await editor.press(key)
  await drag(browser, row(screen, 'notes'), row(screen, 'plan'))
  await expect.poll(() => disk.exists('projects/handbook/plan/notes.md')).toBe(true)
  await expect.poll(() => disk.read('projects/handbook/plan/notes.md')).toBe('start and')
  expect(await disk.exists('projects/handbook/notes.md')).toBe(false)
})

test('a running automation dragged onto a folder stays where it is, and says why', async ({ app, screen, browser, daemon, sandbox, disk }) => {
  await seedProfiles({ daemon, sandbox }, [{ name: 'Personal', color: '#818cf8', terminalAgentCommands: { claude: 'sleep 60' } }])
  await seedProject({ daemon, sandbox }, 'handbook', {
    'agents/reviewer.md': '---\nterminalAgent: claude\n---\n\nReview it.\n',
    'automations/chain.md': '---\nnodes:\n  go: {trigger: manual}\n  review: {after: [go], agent: reviewer}\n---\n',
    'automations/ops/keep.md': '---\nnodes:\n  go: {trigger: manual}\n---\n',
  })
  await app.open('/')
  const automations = screen.getByRole('tree', 'Automations')
  await automations.getByRole('treeitem', 'chain').click()
  const page = screen.getByRole('region', 'Automation chain')
  await page.getByRole('button', 'Run').click()
  await expect(page.getByRole('group', 'review node, running')).toBeVisible()
  await drag(browser, automations.getByRole('treeitem', 'chain'), automations.getByRole('treeitem', 'ops'))
  await expect(screen.getByText('Stop it before moving it: its run is kept under its name.')).toBeVisible()
  expect(await disk.exists('projects/handbook/automations/chain.md')).toBe(true)
  expect(await disk.exists('projects/handbook/automations/ops/chain.md')).toBe(false)
})
