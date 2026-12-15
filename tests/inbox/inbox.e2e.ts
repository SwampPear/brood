import { expect } from 'e2e'
import { test } from '../fixtures/brood.ts'
import { callTool, openNewTab, seedProfiles, seedProject, waitForFile } from '../fixtures/helpers.ts'

test('with no project open there is no inbox button', async ({ app, screen }) => {
  await app.open('/')
  await expect(screen.getByRole('button', 'Inbox')).toHaveCount(0)
})

test('the inbox button opens the inbox in a tab and shows that nothing waits', async ({ app, screen, daemon, sandbox }) => {
  await seedProject({ daemon, sandbox }, 'handbook')
  await app.open('/')
  await expect(screen.getByRole('button', 'Inbox')).toHaveAttribute('aria-pressed', 'false')
  await screen.getByRole('button', 'Inbox').click()
  await expect(screen.getByRole('tab', 'Inbox')).toHaveAttribute('aria-selected', 'true')
  await expect(screen.getByRole('button', 'Inbox')).toHaveAttribute('aria-pressed', 'true')
  await expect(screen.getByText('No terminal agent is waiting on you.')).toBeVisible()
})

test('the inbox is one tab however often the button is pressed, and closing it unpresses the button', async ({ app, screen, daemon, sandbox }) => {
  await seedProject({ daemon, sandbox }, 'handbook')
  await app.open('/')
  await screen.getByRole('button', 'Inbox').click()
  await screen.getByRole('button', 'Inbox').click()
  await expect(screen.getByRole('tab', 'Inbox')).toHaveCount(1)
  await screen.getByRole('button', 'Close Inbox').click()
  await expect(screen.getByRole('tab')).toHaveCount(0)
  await expect(screen.getByRole('button', 'Inbox')).toHaveAttribute('aria-pressed', 'false')
})

test('the inbox tab comes back after a reload', async ({ app, screen, daemon, sandbox }) => {
  await seedProject({ daemon, sandbox }, 'handbook')
  await app.open('/')
  await screen.getByRole('button', 'Inbox').click()
  await app.open('/')
  await expect(screen.getByRole('tab', 'Inbox')).toHaveAttribute('aria-selected', 'true')
})

test("an agent's question marks the inbox, and the answer there reaches the agent and clears it", async ({ app, screen, daemon, sandbox, disk }) => {
  const line = `printf '%s' "$BROOD_MCP_URL" > url.txt`
  await seedProfiles({ daemon, sandbox }, [{ name: 'Personal', color: '#818cf8', terminalAgentCommands: { claude: line } }])
  await seedProject({ daemon, sandbox }, 'handbook')
  await app.open('/')
  await openNewTab(screen, 'Claude Code')
  const url = await waitForFile(disk, 'projects/handbook/url.txt')

  await callTool(url, 'ask_person', { question: 'Drop the old table?' })
  await screen.getByRole('button', 'Inbox, 1 waiting').click()
  const item = screen.getByRole('listitem', 'claude#1')
  await expect(item).toContainText('Drop the old table?')
  await expect(item.getByRole('button', 'Send')).toBeDisabled()
  await item.getByRole('textbox', 'Answer claude#1').fill('Yes, drop it.')
  await item.getByRole('button', 'Send').click()
  await expect(screen.getByText('No terminal agent is waiting on you.')).toBeVisible()
  await expect(screen.getByRole('button', 'Inbox, 1 waiting')).toHaveCount(0)
  expect((await callTool(url, 'a2a_inbox', {})).said).toContain('Yes, drop it.')

  await callTool(url, 'ask_person', { question: 'And the new one?' })
  await item.getByRole('button', 'Open terminal').click()
  await expect(screen.getByRole('tab', 'Claude Code')).toHaveAttribute('aria-selected', 'true')
  await screen.getByRole('button', 'Inbox, 1 waiting').click()
  await item.getByRole('button', 'Dismiss').click()
  await expect(screen.getByText('No terminal agent is waiting on you.')).toBeVisible()
  expect((await callTool(url, 'a2a_inbox', {})).said).toBe('Nothing new.')
})

test('a run that rings for the person waits in the inbox, which opens its terminal', async ({ app, screen, daemon, sandbox }) => {
  const line = `sleep 1; echo trust-this-folder; printf '\\a'; sleep 60; : "$BROOD_TASK"`
  await seedProfiles({ daemon, sandbox }, [{ name: 'Personal', color: '#818cf8', terminalAgentCommands: { claude: line } }])
  const project = await seedProject({ daemon, sandbox }, 'handbook', { 'agents/tidy.md': '---\nterminalAgent: claude\n---\nTidy.\n' })
  await app.open('/')
  await fetch(`${daemon.apiUrl}/api/agents/run`, {
    method: 'POST',
    headers: { 'content-type': 'application/json' },
    body: JSON.stringify({ project, name: 'tidy' }),
  })
  await screen.getByRole('button', 'Inbox, 1 waiting').click()
  await screen.getByRole('listitem', 'tidy').getByRole('button', 'Open terminal').click()
  await expect(screen.getByRole('tab', 'tidy')).toHaveAttribute('aria-selected', 'true')
  await expect(screen.getByText('trust-this-folder', { exact: true })).toBeVisible()
})
