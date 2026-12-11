import { expect } from 'e2e'
import { test } from '../../fixtures/brood.ts'

type Screen = Parameters<Parameters<typeof test>[1]>[0]['screen']

const titleCase = /^(\p{Lu}[^\s]*|to|the|a|an|of|in|on|for)( (\p{Lu}[^\s]*|to|the|a|an|of|in|on|for))*$/u

async function expectStandardOptions(screen: Screen) {
  const items = screen.getByRole('menu').last().getByRole('menuitem')
  await expect(items.first()).toBeVisible()
  for (const label of (await items.allTextContents()).map((text) => text.trim())) {
    expect(label).not.toContain('…')
    expect(label).toMatch(titleCase)
  }
}

test('the project, profile and tab menus offer Title Case options with no ellipsis', async ({ app, screen, api }) => {
  await api.createProfile()
  await api.createProject('handbook')
  await app.open('/')

  await screen.getByRole('button', 'Projects').tap()
  await expectStandardOptions(screen)
  await screen.getByRole('menuitem', 'Select Project').tap()
  await expectStandardOptions(screen)
  await screen.getByRole('menuitemradio', 'handbook').press('Escape')

  await screen.getByRole('button', 'Profiles').tap()
  await expectStandardOptions(screen)
  await screen.getByRole('menuitem', 'Select Profile').tap()
  await expectStandardOptions(screen)
  await screen.getByRole('menuitem', 'New Profile').press('Escape')

  await screen.getByRole('button', 'New tab').click()
  await screen.getByRole('menuitem', 'Terminal').click()
  await screen.getByRole('button', 'New tab').click()
  await screen.getByRole('menuitem', 'Terminal').click()
  await screen.getByRole('tab', 'Terminal').nth(0).secondaryTap()
  await expectStandardOptions(screen)
})
