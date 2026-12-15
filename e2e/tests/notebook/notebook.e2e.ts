import { expect } from 'e2e'
import { test } from '../../fixtures/brood.ts'
import { type Fixtures, openFromTree, writeIntoRepo } from '../../fixtures/helpers.ts'

const ONE_PIXEL_PNG = 'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNkYAAAAAYAAjCB0C8AAAAASUVORK5CYII='

const markdownCell = (id: string, source: string[]) => ({
  cell_type: 'markdown',
  id,
  metadata: {},
  source,
})

const codeCell = (id: string, source: string[], outputs: unknown[] = []) => ({
  cell_type: 'code',
  execution_count: outputs.length ? 1 : null,
  id,
  metadata: {},
  outputs,
  source,
})

const stdout = (text: string) => ({
  name: 'stdout',
  output_type: 'stream',
  text: [text],
})

const notebookOf = (cells: unknown[]) =>
  `${JSON.stringify({ cells, metadata: { language_info: { name: 'python' } }, nbformat: 4, nbformat_minor: 5 }, null, 1)}\n`

const ANALYSIS = [
  markdownCell('intro', ['# Analysis']),
  codeCell('greet', ["print('hello')"], [stdout('hello\n')]),
  codeCell(
    'fails',
    ['1/0'],
    [
      {
        ename: 'ZeroDivisionError',
        evalue: 'division by zero',
        output_type: 'error',
        traceback: ['\x1b[0;31mZeroDivisionError\x1b[0m: division by zero'],
      },
    ],
  ),
  codeCell(
    'plot',
    ['plot()'],
    [
      {
        data: {
          'image/png': ONE_PIXEL_PNG,
          'text/plain': ['<Figure size 1x1>'],
        },
        metadata: {},
        output_type: 'display_data',
      },
    ],
  ),
]

const NOTEBOOK_ON_DISK = 'projects/p/.repos/r/analysis.ipynb'

interface CellOnDisk {
  cell_type: string
  id: string
  source: string[]
  outputs?: unknown[]
}

async function waitForCells(disk: Fixtures['disk'], expected: (cells: CellOnDisk[]) => boolean): Promise<CellOnDisk[]> {
  const deadline = Date.now() + 10_000
  for (;;) {
    const text = await disk.read(NOTEBOOK_ON_DISK)
    const cells = (JSON.parse(text) as { cells: CellOnDisk[] }).cells
    if (expected(cells)) return cells
    if (Date.now() > deadline) throw new Error(`${NOTEBOOK_ON_DISK} holds ${text}`)
    await new Promise((resolve) => setTimeout(resolve, 100))
  }
}

// The notebook is the page of brood's own Jupyter extension, in a frame named for the file.
const notebookOn = (browser: Fixtures['browser'], name = 'analysis.ipynb') => browser.frameLocator(`iframe[title="${name}"]`)

const cell = (browser: Fixtures['browser'], number: number) => notebookOn(browser).getByRole('region', `Cell ${number}`)

test.beforeEach(async ({ api }) => {
  await api.createProfile('tester')
  await api.createProject('p')
  await api.createRepo('r')
})

test('a notebook opens as its cells, with their outputs and colours rather than escape codes', async ({ app, screen, browser, sandbox }) => {
  await writeIntoRepo(sandbox.projectsDir, { 'analysis.ipynb': notebookOf(ANALYSIS) })
  await openFromTree(app, screen, 'analysis.ipynb')

  await expect(cell(browser, 1).getByRole('heading', 'Analysis')).toBeVisible()
  await expect(cell(browser, 2).getByText("print('hello')")).toBeVisible()
  await expect(cell(browser, 2).getByRole('region', 'Outputs').getByText('hello')).toBeVisible()
  await expect(cell(browser, 3).getByRole('region', 'Outputs').getByText('ZeroDivisionError: division by zero')).toBeVisible()
  await expect(cell(browser, 3).getByText('[0;31m', { exact: false })).toHaveCount(0)
  await expect(cell(browser, 4).getByRole('img', '<Figure size 1x1>')).toBeVisible()
})

test('typing in a cell reaches disk as notebook JSON, its outputs and the other cells unchanged', async ({ app, screen, browser, disk, sandbox }) => {
  await writeIntoRepo(sandbox.projectsDir, { 'analysis.ipynb': notebookOf(ANALYSIS) })
  await openFromTree(app, screen, 'analysis.ipynb')

  await cell(browser, 2).getByText("print('hello')").click()
  await expect(cell(browser, 2).getByRole('textbox')).toBeFocused()
  await cell(browser, 2).getByText("print('hello')").click()
  await browser.keyboard.press('End')
  await browser.keyboard.press('Enter')
  await browser.keyboard.type('x = 2')

  const cells = await waitForCells(disk, (cells) => cells[1].source.join('') === "print('hello')\nx = 2")
  expect(cells[1].source).toEqual(["print('hello')\n", 'x = 2'])
  expect(cells[1].outputs).toEqual(ANALYSIS[1].outputs)
  expect([cells[0], ...cells.slice(2)]).toEqual([ANALYSIS[0], ...ANALYSIS.slice(2)])
  expect(await disk.read(NOTEBOOK_ON_DISK)).toMatch(/^\{\n "cells": \[\n {2}\{\n {3}"cell_type": "markdown",[\s\S]*\}\n$/)
})

test('cells can be added, moved, turned into markdown and deleted, and each change reaches disk', async ({ app, screen, browser, disk, sandbox }) => {
  await writeIntoRepo(sandbox.projectsDir, { 'analysis.ipynb': notebookOf(ANALYSIS) })
  await openFromTree(app, screen, 'analysis.ipynb')

  await cell(browser, 4).getByRole('button', 'Delete cell').click()
  await waitForCells(disk, (cells) => cells.map((one) => one.id).join() === 'intro,greet,fails')

  await cell(browser, 3).getByRole('button', 'Move cell up').click()
  await waitForCells(disk, (cells) => cells.map((one) => one.id).join() === 'intro,fails,greet')

  await cell(browser, 2).getByRole('button', 'Turn into markdown').click()
  const turned = await waitForCells(disk, (cells) => cells[1].cell_type === 'markdown')
  expect(turned[1]).toEqual({
    cell_type: 'markdown',
    id: 'fails',
    metadata: {},
    source: ['1/0'],
  })

  await notebookOn(browser).getByRole('button', 'Add markdown cell').click()
  const added = await waitForCells(disk, (cells) => cells.length === 4)
  expect(added[3]).toMatchObject({
    cell_type: 'markdown',
    metadata: {},
    source: [],
  })
  expect(added[3].id).toMatch(/^[0-9a-f]{8}$/)
})

test('a notebook written on disk while it is open shows the new output', async ({ app, screen, browser, sandbox }) => {
  await writeIntoRepo(sandbox.projectsDir, { 'analysis.ipynb': notebookOf([codeCell('run', ['run()'], [stdout('first run\n')])]) })
  await openFromTree(app, screen, 'analysis.ipynb')
  await expect(cell(browser, 1).getByText('first run')).toBeVisible()

  await writeIntoRepo(sandbox.projectsDir, { 'analysis.ipynb': notebookOf([codeCell('run', ['run()'], [stdout('second run\n')])]) })
  await expect(cell(browser, 1).getByText('second run')).toBeVisible()
})

test('a notebook that cannot open as cells opens as text and says why', async ({ app, screen, browser, sandbox }) => {
  await writeIntoRepo(sandbox.projectsDir, { 'old.ipynb': '{"cells": [], "nbformat": 3}\n' })
  await openFromTree(app, screen, 'old.ipynb')

  // Monaco keeps alerts of its own beside the notebook, so the notebook's are looked for inside it.
  const panel = notebookOn(browser, 'old.ipynb').getByRole('main')
  await expect(panel.getByRole('alert')).toHaveText('This notebook is nbformat 3; only nbformat 4 opens as cells. It opens as text.')
  await expect(panel.getByRole('textbox')).toHaveCount(1)
})

test('a script in an HTML output does not run', async ({ app, screen, browser, sandbox }) => {
  const html = "<p>table here</p><script>parent.document.body.dataset.ran = 'yes'; document.body.append('script ran')</script>"
  await writeIntoRepo(sandbox.projectsDir, {
    'analysis.ipynb': notebookOf([
      codeCell(
        'table',
        ['df'],
        [
          {
            data: { 'text/html': [html], 'text/plain': ['df'] },
            execution_count: 1,
            metadata: {},
            output_type: 'execute_result',
          },
        ],
      ),
    ]),
  })
  await openFromTree(app, screen, 'analysis.ipynb')

  const frame = notebookOn(browser).frameLocator('iframe[title="HTML output"]')
  await expect(frame.getByText('table here')).toBeVisible()
  await expect(frame.getByText('script ran')).toHaveCount(0)
  expect(await browser.evaluate(() => document.body.dataset.ran ?? null)).toBeNull()
})

test('a markdown cell shows rendered, opens as its source to edit, and renders again once left', async ({ app, screen, browser, disk, sandbox }) => {
  const source = [
    '## Findings\n',
    '\n',
    '- **bold** point\n',
    '- [docs](https://example.com)\n',
    '\n',
    '<img src="x" onerror="parent.document.body.dataset.ran = \'yes\'">\n',
    '\n',
    'x<style>body { visibility: hidden }</style>',
  ]
  await writeIntoRepo(sandbox.projectsDir, { 'analysis.ipynb': notebookOf([markdownCell('notes', source), codeCell('after', ['x'])]) })
  await openFromTree(app, screen, 'analysis.ipynb')

  await expect(cell(browser, 1).getByRole('heading', 'Findings')).toBeVisible()
  await expect(cell(browser, 1).getByText('bold')).toBeVisible()
  await expect(cell(browser, 1).getByRole('link', 'docs')).toHaveAttribute('target', '_blank')
  await expect(cell(browser, 1).getByText('## Findings')).toHaveCount(0)
  expect(await browser.evaluate(() => document.body.dataset.ran ?? null)).toBeNull()
  expect(await browser.evaluate(() => getComputedStyle(document.body).visibility)).toBe('visible')

  await cell(browser, 1).getByRole('heading', 'Findings').click()
  await expect(cell(browser, 1).getByRole('textbox')).toBeFocused()
  await expect(cell(browser, 1).getByText('## Findings')).toBeVisible()
  await cell(browser, 1).getByText('## Findings').click()
  await browser.keyboard.press('End')
  await browser.keyboard.type(' today')
  await waitForCells(disk, (cells) => cells[0].source[0] === '## Findings today\n')

  await cell(browser, 2).getByText('x').click()
  await expect(cell(browser, 1).getByRole('heading', 'Findings today')).toBeVisible()
  await expect(cell(browser, 1).getByRole('textbox')).toHaveCount(0)
})

test('an image the markdown links to by a path beside the notebook shows', async ({ app, screen, browser, sandbox }) => {
  await writeIntoRepo(sandbox.projectsDir, {
    'docs/images/dot.png': Buffer.from(ONE_PIXEL_PNG, 'base64'),
    'docs/analysis.ipynb': notebookOf([markdownCell('figure', ['![the data flow](images/dot.png)\n', '<img src="images/dot.png" alt="raw tag">'])]),
  })
  await openFromTree(app, screen, 'docs', 'analysis.ipynb')

  for (const alt of ['the data flow', 'raw tag']) {
    await expect(cell(browser, 1).getByRole('img', alt)).toBeVisible()
    await expect(cell(browser, 1).getByRole('img', alt)).toHaveAttribute('src', `data:image/png;base64,${ONE_PIXEL_PNG}`)
  }
})

test('line numbers turned on in Settings show in each cell', async ({ app, screen, browser, disk, sandbox }) => {
  await app.open('/settings?section=extensions&extension=builtin%3Ajupyter')
  await screen.getByRole('tabpanel', 'Extensions').getByRole('switch', 'Line numbers in cells').click()
  await expect.poll(async () => JSON.parse(await disk.read('userData/extension-settings/builtin/jupyter.json'))).toMatchObject({ lineNumbers: true })

  await writeIntoRepo(sandbox.projectsDir, { 'analysis.ipynb': notebookOf(ANALYSIS) })
  await openFromTree(app, screen, 'analysis.ipynb')
  await cell(browser, 2).getByText("print('hello')").click()
  await expect(notebookOn(browser).locator('[aria-label="Cell 2"] .line-numbers').first()).toHaveText('1')
})
