import type { test } from './brood.ts'

export type Fixtures = Parameters<Parameters<typeof test>[1]>[0]
export type Screen = Fixtures['screen']

export const row = (screen: Screen, name: string) => screen.getByRole('treeitem', name)

export async function waitForFile(disk: Fixtures['disk'], path: string) {
  const deadline = Date.now() + 10_000
  while (!(await disk.exists(path)) || (await disk.read(path)) === '') {
    if (Date.now() > deadline) throw new Error(`${path} never appeared`)
    await new Promise((resolve) => setTimeout(resolve, 100))
  }
  return disk.read(path)
}
