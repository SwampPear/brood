import { mkdir, writeFile } from 'node:fs/promises'
import { dirname, join } from 'node:path'
import type { test } from './brood.ts'

export type Fixtures = Parameters<Parameters<typeof test>[1]>[0]
export type Screen = Fixtures['screen']

// A file other than a note carries its extension as a tag, which is part of its row's name.
export const row = (screen: Screen, name: string) =>
  screen.getByRole('treeitem', { name: new RegExp(`^${name.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')}(?: [a-z0-9]+)?$`) })

export async function waitForFile(disk: Fixtures['disk'], path: string) {
  const deadline = Date.now() + 10_000
  while (!(await disk.exists(path)) || (await disk.read(path)) === '') {
    if (Date.now() > deadline) throw new Error(`${path} never appeared`)
    await new Promise((resolve) => setTimeout(resolve, 100))
  }
  return disk.read(path)
}

// Makes a project in the sandbox, its notes and its repos' files as paths from the project folder (`.repos/site/src/main.rs`), and opens it.
export async function seedProject(fixtures: Pick<Fixtures, 'daemon' | 'sandbox'>, name: string, files: Record<string, string> = {}) {
  const folder = join(fixtures.sandbox.projectsDir, name)
  await mkdir(join(folder, '.repos'), { recursive: true })
  for (const [path, content] of Object.entries(files)) {
    await mkdir(dirname(join(folder, path)), { recursive: true })
    await writeFile(join(folder, path), content)
  }
  const response = await fetch(`${fixtures.daemon.apiUrl}/api/projects/open`, {
    method: 'PUT',
    headers: { 'content-type': 'application/json' },
    body: JSON.stringify({ folder }),
  })
  if (!response.ok) throw new Error(`opening ${folder} answered ${response.status}`)
  return folder
}
