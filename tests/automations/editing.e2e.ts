import { expect } from "e2e";
import { test } from "../fixtures/brood.ts";
import { type Fixtures, row, seedProject } from "../fixtures/helpers.ts";

type Element = ReturnType<Fixtures["screen"]["getByRole"]>;

const FILE = "projects/handbook/automations/chain.md";
const AGENT = "---\nterminalAgent: claude\n---\n\nDo it.\n";
const EMPTY = "---\nactive: false\nnodes: {}\n---\n";
const CHAIN = `---
active: false
nodes:
  go: {trigger: manual}
  review: {after: [go], agent: reviewer}
  # Mends what was found.
  fix: {after: [review], agent: fixer} # once reviewed
---

Notes.
`;

async function openAutomation(
  {
    app,
    screen,
    daemon,
    sandbox,
  }: Pick<Fixtures, "app" | "screen" | "daemon" | "sandbox">,
  text: string,
  agents = true,
) {
  await seedProject({ daemon, sandbox }, "handbook", {
    ...(agents && { "agents/fixer.md": AGENT, "agents/reviewer.md": AGENT }),
    "automations/chain.md": text,
  });
  await app.open("/");
  await row(screen, "chain").click();
  const page = screen.getByRole("region", "Automation chain");
  await expect(page.getByRole("figure", "Diagram")).toBeVisible();
  return {
    page,
    card: (name: string) => page.getByRole("group", `${name} node`),
  };
}

const expectFile = (disk: Fixtures["disk"], text: string) =>
  expect.poll(() => disk.read(FILE)).toBe(text);

async function add(page: Element, ...path: string[]) {
  await page.getByRole("button", "Add Node").click();
  for (const name of path) await page.getByRole("menuitem", name).click();
}

async function drag(
  browser: Fixtures["browser"],
  from: Element,
  to: { x: number; y: number },
) {
  const box = (await from.boundingBox())!;
  const start = { x: box.x + box.width / 2, y: box.y + box.height / 2 };
  await browser.mouse.move(start.x, start.y);
  await browser.mouse.down();
  for (let step = 1; step <= 10; step++)
    await browser.mouse.move(
      start.x + ((to.x - start.x) * step) / 10,
      start.y + ((to.y - start.y) * step) / 10,
    );
  await browser.mouse.up();
}

async function inside(element: Element) {
  const box = (await element.boundingBox())!;
  return { x: box.x + 12, y: box.y + 8 };
}

test("an automation is built on its page: a trigger, then steps, each joined by a line drawn to it or added after the one selected", async ({
  app,
  screen,
  browser,
  daemon,
  sandbox,
  disk,
}) => {
  const { page, card } = await openAutomation(
    { app, screen, daemon, sandbox },
    EMPTY,
  );
  await add(page, "Agent");
  await add(page, "Trigger", "Manual");
  await expectFile(
    disk,
    "---\nactive: false\nnodes:\n  step: {agent: fixer}\n  trigger: {trigger: manual}\n---\n",
  );

  await card("trigger").hover();
  await drag(
    browser,
    card("trigger").getByLabel("Draw a line from the right"),
    await inside(card("step")),
  );
  await expect(
    page.getByRole("group", "Line from trigger to step"),
  ).toHaveCount(1);
  await card("step").click({ position: { x: 100, y: 10 } });
  await add(page, "Agent");
  await card("step").getByRole("button", "Agent").click();
  await screen.getByRole("menuitemradio", "reviewer").click();
  await expectFile(
    disk,
    "---\nactive: false\nnodes:\n  step: {after: [trigger], agent: reviewer}\n  trigger: {trigger: manual}\n  step 2: {after: [step], agent: fixer}\n---\n",
  );
  await expect(page.getByRole("button", "Run")).toBeEnabled();
});

test("a step's agent is picked through the folders it is kept in", async ({
  app,
  screen,
  daemon,
  sandbox,
  disk,
}) => {
  await seedProject({ daemon, sandbox }, "handbook", {
    "agents/reviewer.md": AGENT,
    "agents/ops/sweep.md": AGENT,
    "agents/ops/nightly/backup.md": AGENT,
    "automations/chain.md": CHAIN,
  });
  await app.open("/");
  await row(screen, "chain").click();
  const card = screen
    .getByRole("region", "Automation chain")
    .getByRole("group", "review node");
  await card.getByRole("button", "Agent").click();
  await expect(screen.getByRole("menuitemradio", "sweep")).toHaveCount(0);
  await screen.getByRole("menuitem", "ops").click();
  await screen.getByRole("menuitem", "nightly").click();
  await screen.getByRole("menuitemradio", "backup").click();
  await expectFile(
    disk,
    CHAIN.replace("agent: reviewer", "agent: ops/nightly/backup"),
  );
  await expect(card.getByRole("button", "Agent")).toHaveText(
    "ops/nightly/backup",
  );
});

test("an automation with an input and an output is added as a step, and picked through its folders", async ({
  app,
  screen,
  daemon,
  sandbox,
  disk,
}) => {
  const NESTED = "---\nnodes:\n  in: {trigger: input}\n  out: {after: [in], output: true}\n---\n";
  await seedProject({ daemon, sandbox }, "handbook", {
    "agents/fixer.md": AGENT,
    "automations/chain.md": EMPTY,
    "automations/ops/fixing.md": NESTED,
    "automations/ops/other.md": NESTED,
    "automations/plain.md": "---\nnodes:\n  go: {trigger: manual}\n---\n",
  });
  await app.open("/");
  await row(screen, "chain").click();
  const page = screen.getByRole("region", "Automation chain");
  await add(page, "Automation");
  await expectFile(
    disk,
    "---\nactive: false\nnodes:\n  step: {automation: ops/fixing}\n---\n",
  );
  const card = page.getByRole("group", "step node");
  await card.getByRole("button", "Automation").click();
  await expect(screen.getByRole("menuitemradio", "plain")).toHaveCount(0);
  await screen.getByRole("menuitem", "ops").click();
  await screen.getByRole("menuitemradio", "other").click();
  await expectFile(
    disk,
    "---\nactive: false\nnodes:\n  step: {automation: ops/other}\n---\n",
  );

  await add(page, "Trigger", "Input");
  await add(page, "Output");
  await expect(page.getByRole("group", "trigger node")).toContainText(
    "Handed in by the automation that runs it",
  );
  await expect(page.getByRole("group", "output node")).toContainText(
    "Handed back to the automation that runs it",
  );
  await expectFile(
    disk,
    "---\nactive: false\nnodes:\n  step: {automation: ops/other}\n  trigger: {trigger: input}\n  output: {after: [trigger], output: true}\n---\n",
  );
});

test("a node renamed keeps its links, a name taken is refused with why, and undo brings the old one back", async ({
  app,
  screen,
  browser,
  daemon,
  sandbox,
  disk,
}) => {
  const { page, card } = await openAutomation(
    { app, screen, daemon, sandbox },
    CHAIN,
  );
  await card("review").getByText("review", { exact: true }).dblclick();
  await page.getByRole("textbox", "Node name").fill("look");
  await browser.keyboard.press("Enter");
  await expectFile(
    disk,
    CHAIN.replace("  review:", "  look:").replace("[review]", "[look]"),
  );

  await card("look").getByText("look", { exact: true }).dblclick();
  await page.getByRole("textbox", "Node name").fill("fix");
  await browser.keyboard.press("Enter");
  await expect(page.getByRole("alert")).toContainText(
    "Another node is named fix.",
  );
  await expect(card("look")).toBeVisible();

  await browser.keyboard.press("ControlOrMeta+z");
  await expect(card("review")).toBeVisible();
  await expectFile(disk, CHAIN);
});

test("a node moved stays where it was put, and the file keeps its other lines", async ({
  app,
  screen,
  browser,
  daemon,
  sandbox,
  disk,
}) => {
  const { card } = await openAutomation(
    { app, screen, daemon, sandbox },
    CHAIN,
  );
  const before = (await card("fix").boundingBox())!;
  await drag(browser, card("fix").getByText("fix", { exact: true }), {
    x: before.x + before.width / 2,
    y: before.y + 200,
  });
  await expect
    .poll(() => disk.read(FILE))
    .toMatch(/\nlayout:\n {2}fix: \[-?\d+, \d+\]\n---\n\nNotes\.\n$/);
  expect((await disk.read(FILE)).replace(/layout:\n.*\n/, "")).toBe(CHAIN);

  await browser.reload();
  await expect(card("fix")).toBeVisible();
  const [review, fix] = [
    (await card("review").boundingBox())!,
    (await card("fix").boundingBox())!,
  ];
  expect(fix.y).toBeGreaterThan(review.y + 50);
});

test("a line a run could not follow is refused with why", async ({
  app,
  screen,
  browser,
  daemon,
  sandbox,
  disk,
}) => {
  const { page, card } = await openAutomation(
    { app, screen, daemon, sandbox },
    CHAIN,
  );
  await card("fix").hover();
  await drag(
    browser,
    card("fix").getByLabel("Draw a line from the right"),
    await inside(card("review")),
  );
  await expect(page.getByRole("alert")).toContainText(
    "review would come after itself.",
  );
  expect(await disk.read(FILE)).toBe(CHAIN);
});

test("nodes are removed, copied and pasted from the keyboard as shapes are", async ({
  app,
  screen,
  browser,
  daemon,
  sandbox,
  disk,
}) => {
  const { card } = await openAutomation(
    { app, screen, daemon, sandbox },
    CHAIN,
  );
  await card("fix").click({ position: { x: 100, y: 10 } });
  await browser.keyboard.press("Delete");
  await expect(card("fix")).toHaveCount(0);
  await expectFile(disk, CHAIN.replace(/ {2}fix:.*\n/, ""));
  await browser.keyboard.press("ControlOrMeta+z");
  await expectFile(disk, CHAIN);

  await card("review").click({ position: { x: 100, y: 10 } });
  await browser.keyboard.press("ControlOrMeta+c");
  await browser.keyboard.press("ControlOrMeta+v");
  await expect(card("review 2")).toBeVisible();
  await expect
    .poll(() => disk.read(FILE))
    .toContain("  review 2: {agent: reviewer}\n");
});

test("keys pressed away from the diagram leave its nodes alone", async ({
  app,
  screen,
  browser,
  daemon,
  sandbox,
  disk,
}) => {
  const { page, card } = await openAutomation(
    { app, screen, daemon, sandbox },
    CHAIN,
  );
  await card("fix").click({ position: { x: 100, y: 10 } });
  await expect(card("fix")).toHaveAttribute("aria-selected", "true");
  await page.getByRole("switch", "Active").focus();
  await browser.keyboard.press("Delete");
  await page.getByRole("switch", "Active").click();
  await expectFile(disk, CHAIN.replace("active: false", "active: true"));
});

test("a schedule and a repo are edited on their cards", async ({
  app,
  screen,
  browser,
  daemon,
  sandbox,
  disk,
}) => {
  const { page, card } = await openAutomation(
    { app, screen, daemon, sandbox },
    EMPTY,
  );
  await add(page, "Trigger", "Schedule");
  await card("trigger").getByLabel("Every").fill("3");
  await browser.keyboard.press("Enter");
  await card("trigger").getByRole("button", "Unit").click();
  await screen.getByRole("menuitemradio", "Day").click();
  await add(page, "Trigger", "GitHub", "Pull Request");
  await expect(page.getByRole("alert")).toContainText(
    "not a repo written as owner/name",
  );
  await card("trigger 2").getByLabel("Repo").fill("octo/site");
  await browser.keyboard.press("Enter");
  await expectFile(
    disk,
    '---\nactive: false\nnodes:\n  trigger: {trigger: {every: 72h}}\n  trigger 2: {trigger: {github: {"on": pull_request, repo: octo/site}}}\n---\n',
  );
  await expect(page.getByRole("alert")).toHaveCount(0);
});

test("a project with no agents offers no step to add", async ({
  app,
  screen,
  daemon,
  sandbox,
}) => {
  const { page } = await openAutomation(
    { app, screen, daemon, sandbox },
    EMPTY,
    false,
  );
  await page.getByRole("button", "Add Node").click();
  await page.getByRole("menuitem", "Trigger").click();
  await expect(page.getByRole("menuitem", "Manual")).toBeVisible();
  await expect(page.getByRole("menuitem", "Agent")).toHaveCount(0);
});

test("the node menu holds triggers in a menu of their own, and GitHub ones in another inside it", async ({
  app,
  screen,
  daemon,
  sandbox,
  disk,
}) => {
  const { page } = await openAutomation(
    { app, screen, daemon, sandbox },
    EMPTY,
  );
  await page.getByRole("button", "Add Node").click();
  const nodes = page.getByRole("menu", "Nodes");
  await expect(nodes.getByRole("menuitem", "Agent")).toBeVisible();
  await expect(nodes.getByRole("menuitem", "Manual")).toHaveCount(0);

  await nodes.getByRole("menuitem", "Trigger").hover();
  const triggers = page.getByRole("menu", "Trigger");
  await expect(triggers.getByRole("menuitem", "Schedule")).toBeVisible();
  await expect(triggers.getByRole("menuitem", "Issue")).toHaveCount(0);
  await triggers.getByRole("menuitem", "GitHub").hover();
  await page.getByRole("menu", "GitHub").getByRole("menuitem", "Issue").click();

  await expect(page.getByRole("menu", "Nodes")).toHaveCount(0);
  await expectFile(
    disk,
    '---\nactive: false\nnodes:\n  trigger: {trigger: {github: {"on": issue, repo: ""}}}\n---\n',
  );
});

test("the GitHub trigger, its pull request and its issue each show an icon of their own, and the card shows its event's", async ({
  app,
  screen,
  browser,
  daemon,
  sandbox,
}) => {
  const { page, card } = await openAutomation(
    { app, screen, daemon, sandbox },
    EMPTY,
  );
  await add(page, "Trigger", "GitHub");
  await expect(page.getByRole("menuitem", "Issue")).toBeVisible();
  const [trigger, github, pullRequest, issue] = await browser.evaluate(() =>
    ["Trigger", "GitHub", "Pull Request", "Issue"].map((name) =>
      [...document.querySelectorAll('[role="menuitem"]')]
        .find((item) => item.textContent === name)
        ?.querySelector("svg path")
        ?.getAttribute("d"),
    ),
  );
  expect(new Set([trigger, github, pullRequest, issue]).size).toBe(4);

  await page.getByRole("menuitem", "Pull Request").click();
  await expect(card("trigger")).toBeVisible();
  const cardIcon = await browser.evaluate(() =>
    document
      .querySelector('[role="group"][aria-label="trigger node"] svg path')
      ?.getAttribute("d"),
  );
  expect(cardIcon).toBe(pullRequest);
});
