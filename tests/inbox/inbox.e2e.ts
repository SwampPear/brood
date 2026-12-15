import { expect } from 'e2e'
import { test } from '../fixtures/brood.ts'
import { seedProject } from '../fixtures/helpers.ts'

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
