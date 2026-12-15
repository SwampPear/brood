import { expect } from 'e2e'
import { test } from '../../fixtures/brood.ts'
import { type Fixtures, openFromTree, writeIntoRepo } from '../../fixtures/helpers.ts'

type Side = 'top' | 'right' | 'bottom' | 'left'
type Element = ReturnType<Fixtures['screen']['getByRole']>

interface Point {
  x: number
  y: number
}

interface ShapeOnDisk {
  id: string
  kind: string
  x: number
  y: number
  width: number
  height: number
  text: string
  style: Record<string, unknown>
}

interface LineOnDisk {
  id: string
  from: { shape: string; side: Side }
  to: { shape: string; side: Side }
  kind: string
  arrows: string
  text: string
  style: Record<string, unknown>
}

interface Chart {
  version: 1
  shapes: ShapeOnDisk[]
  lines: LineOnDisk[]
}

const GRID = 16
const CHART_ON_DISK = 'projects/p/.repos/r/flow.chart'

const shapeOf = (id: string, text: string, x: number, y: number): ShapeOnDisk => ({
  id,
  kind: 'process',
  x,
  y,
  width: 160,
  height: 80,
  text,
  style: {},
})

const START = shapeOf('start001', 'Start', 0, 0)
// End sits lower than Start, so the line between them bends: a level line is a box of no height, which the browser reports as hidden.
const END = shapeOf('end00001', 'End', 320, 160)
const START_TO_END: LineOnDisk = {
  id: 'line0001',
  from: { shape: START.id, side: 'right' },
  to: { shape: END.id, side: 'left' },
  kind: 'orthogonal',
  arrows: 'end',
  text: '',
  style: {},
}

const chartOf = (shapes: ShapeOnDisk[], lines: LineOnDisk[] = []) => `${JSON.stringify({ version: 1, shapes, lines }, null, 2)}\n`

async function waitForChart(disk: Fixtures['disk'], expected: (chart: Chart) => boolean): Promise<Chart> {
  const deadline = Date.now() + 10_000
  for (;;) {
    const text = await disk.read(CHART_ON_DISK)
    if (text.trim() !== '') {
      const chart = JSON.parse(text) as Chart
      if (expected(chart)) return chart
    }
    if (Date.now() > deadline) throw new Error(`${CHART_ON_DISK} holds ${text}`)
    await new Promise((resolve) => setTimeout(resolve, 100))
  }
}

// The chart is the page of brood's own charts extension, in a frame named for the file.
const chartOn = (browser: Fixtures['browser']) => browser.frameLocator('iframe[title="flow.chart"]')

const shape = (browser: Fixtures['browser'], name: string | RegExp) =>
  chartOn(browser).getByRole('group', typeof name === 'string' ? `${name} shape` : name)

async function centreOf(element: Element): Promise<Point> {
  const box = (await element.boundingBox())!
  return { x: box.x + box.width / 2, y: box.y + box.height / 2 }
}

// React Flow starts a drag only once the pointer has moved a few pixels, so the pointer travels in steps.
async function dragWithMouse(browser: Fixtures['browser'], from: Point, to: Point) {
  await browser.mouse.move(from.x, from.y)
  await browser.mouse.down()
  for (let step = 1; step <= 10; step++) await browser.mouse.move(from.x + ((to.x - from.x) * step) / 10, from.y + ((to.y - from.y) * step) / 10)
  await browser.mouse.up()
}

test.beforeEach(async ({ api }) => {
  await api.createProfile('tester')
  await api.createProject('p')
  await api.createRepo('r')
})

test('an empty chart opens as an empty canvas, and the file stays empty', async ({ app, screen, browser, disk, sandbox }) => {
  await writeIntoRepo(sandbox.projectsDir, { 'flow.chart': '' })
  await openFromTree(app, screen, 'flow.chart')

  await expect(chartOn(browser).getByRole('button', 'Add Shape')).toBeVisible()
  await expect(chartOn(browser).getByRole('menu', 'Shapes')).toHaveCount(0)
  await expect(chartOn(browser).getByRole('toolbar', 'Style')).toHaveCount(0)
  await expect(shape(browser, / shape$/)).toHaveCount(0)
  // Brood saves a moment after the page hands a file back, so the file is read again once that moment has passed.
  await new Promise((resolve) => setTimeout(resolve, 1_000))
  expect(await disk.read(CHART_ON_DISK)).toBe('')
})

test('a shape dragged from the library reaches disk, snapped to the grid', async ({ app, screen, browser, disk, sandbox }) => {
  await writeIntoRepo(sandbox.projectsDir, { 'flow.chart': '' })
  await openFromTree(app, screen, 'flow.chart')

  await chartOn(browser).getByRole('button', 'Add Shape').click()
  const library = chartOn(browser).getByRole('menu', 'Shapes')
  const libraryBox = (await library.boundingBox())!
  await dragWithMouse(browser, await centreOf(library.getByRole('menuitem', 'Process')), {
    x: libraryBox.x + libraryBox.width + 300,
    y: libraryBox.y + libraryBox.height / 2,
  })

  await expect(shape(browser, /^process shape$/i)).toBeVisible()
  const chart = await waitForChart(disk, (chart) => chart.shapes.length === 1)
  expect(chart.shapes[0]).toMatchObject({ kind: 'process', text: '' })
  expect(chart.shapes[0].x % GRID).toBe(0)
  expect(chart.shapes[0].y % GRID).toBe(0)
  expect(chart.lines).toEqual([])
})

test('a shape picked from the menu lands in the canvas and the menu closes', async ({ app, screen, browser, disk, sandbox }) => {
  await writeIntoRepo(sandbox.projectsDir, { 'flow.chart': '' })
  await openFromTree(app, screen, 'flow.chart')

  await chartOn(browser).getByRole('button', 'Add Shape').click()
  await chartOn(browser).getByRole('menu', 'Shapes').getByRole('menuitem', 'Decision').click()

  await expect(shape(browser, /^decision shape$/i)).toBeVisible()
  await expect(chartOn(browser).getByRole('menu', 'Shapes')).toHaveCount(0)
  const chart = await waitForChart(disk, (chart) => chart.shapes.length === 1)
  expect(chart.shapes[0]).toMatchObject({ kind: 'decision', text: '' })
})

test('a line drawn from one shape to the side of another reaches disk with both ends', async ({ app, screen, browser, disk, sandbox }) => {
  await writeIntoRepo(sandbox.projectsDir, { 'flow.chart': chartOf([START, END]) })
  await openFromTree(app, screen, 'flow.chart')

  const start = shape(browser, 'Start')
  const end = shape(browser, 'End')
  await start.hover()
  const endBox = (await end.boundingBox())!
  await dragWithMouse(browser, await centreOf(start.getByLabel('Draw a line from the right')), { x: endBox.x + 12, y: endBox.y + endBox.height / 2 })

  const chart = await waitForChart(disk, (chart) => chart.lines.length === 1)
  expect(chart.lines[0]).toMatchObject({ from: { shape: START.id, side: 'right' }, to: { shape: END.id, side: 'left' } })
  expect(chart.shapes).toEqual([START, END])
  await expect(chartOn(browser).getByRole('group', 'Line from Start to End')).toBeVisible()
})

test('a shape moved keeps its line, and the file has its new place', async ({ app, screen, browser, disk, sandbox }) => {
  await writeIntoRepo(sandbox.projectsDir, { 'flow.chart': chartOf([START, END], [START_TO_END]) })
  await openFromTree(app, screen, 'flow.chart')

  const from = await centreOf(shape(browser, 'Start'))
  await dragWithMouse(browser, from, { x: from.x, y: from.y + 200 })

  const chart = await waitForChart(disk, (chart) => chart.shapes[0].y > START.y)
  expect(chart.shapes[0]).toMatchObject({ id: START.id, x: START.x })
  expect(chart.shapes[0].y % GRID).toBe(0)
  expect(chart.shapes[1]).toEqual(END)
  expect(chart.lines).toEqual([START_TO_END])
  await expect(chartOn(browser).getByRole('group', 'Line from Start to End')).toBeVisible()
})

test('text typed into a shape reaches disk', async ({ app, screen, browser, disk, sandbox }) => {
  await writeIntoRepo(sandbox.projectsDir, { 'flow.chart': chartOf([shapeOf('blank001', '', 0, 0)]) })
  await openFromTree(app, screen, 'flow.chart')

  await shape(browser, /^process shape$/i).dblclick()
  await expect(chartOn(browser).getByRole('textbox', 'Shape text')).toBeFocused()
  await browser.keyboard.type('Check stock')
  await browser.keyboard.press('Escape')

  await expect(shape(browser, 'Check stock')).toBeVisible()
  await expect(chartOn(browser).getByRole('textbox', 'Shape text')).toHaveCount(0)
  const chart = await waitForChart(disk, (chart) => chart.shapes[0].text === 'Check stock')
  expect(chart.shapes[0]).toEqual({ ...shapeOf('blank001', '', 0, 0), text: 'Check stock' })
})

test('a deleted shape takes its lines with it, and undo brings both back', async ({ app, screen, browser, disk, sandbox }) => {
  await writeIntoRepo(sandbox.projectsDir, { 'flow.chart': chartOf([START, END], [START_TO_END]) })
  await openFromTree(app, screen, 'flow.chart')

  await shape(browser, 'Start').click()
  await browser.keyboard.press('Delete')
  await expect(shape(browser, 'Start')).toHaveCount(0)
  await expect(chartOn(browser).getByRole('group', 'Line from Start to End')).toHaveCount(0)
  const deleted = await waitForChart(disk, (chart) => chart.shapes.length === 1)
  expect(deleted).toEqual({ version: 1, shapes: [END], lines: [] })

  await browser.keyboard.press('ControlOrMeta+z')
  await expect(shape(browser, 'Start')).toBeVisible()
  await expect(chartOn(browser).getByRole('group', 'Line from Start to End')).toBeVisible()
  const restored = await waitForChart(disk, (chart) => chart.shapes.length === 2)
  expect(restored).toEqual({ version: 1, shapes: [START, END], lines: [START_TO_END] })
})

test('a chart written on disk while it is open shows the new shapes', async ({ app, screen, browser, sandbox }) => {
  await writeIntoRepo(sandbox.projectsDir, { 'flow.chart': chartOf([START]) })
  await openFromTree(app, screen, 'flow.chart')
  await expect(shape(browser, 'Start')).toBeVisible()

  await writeIntoRepo(sandbox.projectsDir, { 'flow.chart': chartOf([START, END], [START_TO_END]) })
  await expect(shape(browser, 'End')).toBeVisible()
  await expect(chartOn(browser).getByRole('group', 'Line from Start to End')).toBeVisible()
})

test('a broken chart shows its error and is left byte for byte', async ({ app, screen, browser, disk, sandbox }) => {
  const broken = '{"version": 1, "shapes": [\n'
  await writeIntoRepo(sandbox.projectsDir, { 'flow.chart': broken })
  await openFromTree(app, screen, 'flow.chart')

  await expect(chartOn(browser).getByRole('alert')).toHaveText(/^This chart is not valid JSON: /)
  await new Promise((resolve) => setTimeout(resolve, 1_000))
  expect(await disk.read(CHART_ON_DISK)).toBe(broken)
})

test('the grid turned off in Settings is not drawn behind a chart', async ({ app, screen, browser, disk, sandbox }) => {
  await app.open('/settings?section=extensions&extension=builtin%3Acharts')
  await screen.getByRole('tabpanel', 'Extensions').getByRole('switch', 'Show the grid').click()
  await expect.poll(async () => JSON.parse(await disk.read('userData/extension-settings/builtin/charts.json'))).toMatchObject({ grid: false })

  await writeIntoRepo(sandbox.projectsDir, { 'flow.chart': chartOf([START]) })
  await openFromTree(app, screen, 'flow.chart')
  await expect(shape(browser, 'Start')).toBeVisible()
  await expect(chartOn(browser).locator('[data-testid="rf__background"]')).toHaveCount(0)
})

test('a chart open in a tab takes a setting changed in Settings once the person comes back to it', async ({ app, screen, browser, sandbox }) => {
  await writeIntoRepo(sandbox.projectsDir, { 'flow.chart': chartOf([START]) })
  await openFromTree(app, screen, 'flow.chart')
  await expect(chartOn(browser).locator('[data-testid="rf__background"]')).toHaveCount(1)

  await app.open('/settings?section=extensions&extension=builtin%3Acharts')
  await screen.getByRole('tabpanel', 'Extensions').getByRole('switch', 'Show the grid').click()
  await expect(screen.getByRole('tabpanel', 'Extensions').getByRole('switch', 'Show the grid')).toHaveAttribute('aria-checked', 'false')

  await app.open('/')
  await expect(shape(browser, 'Start')).toBeVisible()
  await expect(chartOn(browser).locator('[data-testid="rf__background"]')).toHaveCount(0)
})
