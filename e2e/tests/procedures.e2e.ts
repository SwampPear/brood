import { mkdir, writeFile } from "node:fs/promises";
import { join } from "node:path";
import { expect } from "e2e";
import { test } from "../fixtures/brood.ts";

// Claude's line stands in for the agent: it appends the instructions it was handed to a file, so the test reads the order the steps ran in. Each step runs one of two saved automations, told first and second.
test.beforeEach(async ({ api, sandbox }) => {
  await api.createProfile("tester");
  await api.createProject("p");
  await api.request("PUT", "/api/profiles", {
    from: "tester",
    agentCommands: { claude: `printf '%s\\n' "$BROOD_TASK" >> order.txt` },
  });
  const automations = join(sandbox.projectsDir, "p", "automations");
  await mkdir(automations, { recursive: true });
  for (const name of ["first", "second"])
    await writeFile(
      join(automations, `${name}.md`),
      `---\nagent: claude\n---\n${name}\n`,
    );
});

test("a two-step procedure built on the page is saved as a file, and running it runs each step after the one before", async ({
  app,
  screen,
  disk,
}) => {
  await app.open("/");
  await screen.getByRole("button", "Options for Procedures").tap();
  await screen.getByRole("menuitem", "New Procedure").tap();

  const panel = screen.getByRole("tabpanel", "Untitled");
  await panel.getByRole("button", "Add Node").tap();
  await screen.getByRole("menuitem", "Manual").tap();
  await panel.getByRole("button", "Add Node").tap();
  await screen.getByRole("menuitem", "Automation").tap();
  await panel.getByRole("button", "Add Node").tap();
  await screen.getByRole("menuitem", "Automation").tap();
  await panel.getByRole("complementary", "Node").getByRole("button", "Automation").tap();
  await screen.getByRole("menuitemradio", "second").tap();
  await expect
    .poll(() =>
      disk
        .exists("projects/p/procedures/Untitled.md")
        .then(
          (there) => there && disk.read("projects/p/procedures/Untitled.md"),
        ),
    )
    .toBe(
      "---\nactive: false\nnodes:\n  trigger: {trigger: manual}\n  automation: {after: [trigger], automation: first}\n  automation 2: {after: [automation], automation: second}\n---\n",
    );

  await panel.getByRole("button", "Run").tap();
  await expect
    .poll(() =>
      disk
        .exists("projects/p/order.txt")
        .then((there) => there && disk.read("projects/p/order.txt")),
    )
    .toBe("first\nsecond\n");
  await expect(panel.getByLabel("automation 2 node, ended")).toBeVisible();
});

test("New Procedure opens an Untitled procedure at once, and a step can be made to come after another by ticking it", async ({
  app,
  screen,
  disk,
}) => {
  await app.open("/");
  await screen.getByRole("button", "Options for Procedures").tap();
  await screen.getByRole("menuitem", "New Procedure").tap();
  await expect(screen.getByRole("tab", "Untitled")).toHaveAttribute(
    "aria-selected",
    "true",
  );

  const panel = screen.getByRole("tabpanel", "Untitled");
  await panel.getByRole("button", "Add Node").tap();
  await screen.getByRole("menuitem", "Automation").tap();
  await panel.getByRole("button", "Add Node").tap();
  await screen.getByRole("menuitem", "Manual").tap();
  await panel.getByLabel("automation node").tap();
  await panel.getByRole("checkbox", "trigger").check();
  await expect
    .poll(() =>
      disk
        .exists("projects/p/procedures/Untitled.md")
        .then(
          (there) => there && disk.read("projects/p/procedures/Untitled.md"),
        ),
    )
    .toContain("automation: {after: [trigger], automation: first}");
});

test("the page offers no agent step, and an empty diagram says nothing", async ({
  app,
  screen,
}) => {
  await app.open("/");
  await screen.getByRole("button", "Options for Procedures").tap();
  await screen.getByRole("menuitem", "New Procedure").tap();
  const panel = screen.getByRole("tabpanel", "Untitled");
  await panel.getByRole("button", "Add Node").tap();
  await expect(screen.getByRole("menuitem", "Automation")).toBeVisible();
  await expect(screen.getByRole("menuitem", "Agent Step")).toHaveCount(0);
  await expect(panel.getByText("Add a trigger")).toHaveCount(0);
  await expect(panel.getByText("Not run yet")).toHaveCount(0);
});

test("a procedure saves itself: the page has no Save button, and a change to a saved one is written to its file", async ({
  app,
  screen,
  disk,
}) => {
  await app.open("/");
  await screen.getByRole("button", "Options for Procedures").tap();
  await screen.getByRole("menuitem", "New Procedure").tap();

  const panel = screen.getByRole("tabpanel", "Untitled");
  await expect(panel.getByRole("button", "Save")).toHaveCount(0);
  await panel.getByRole("button", "Add Node").tap();
  await screen.getByRole("menuitem", "Manual").tap();
  await expect
    .poll(() =>
      disk
        .exists("projects/p/procedures/Untitled.md")
        .then(
          (there) => there && disk.read("projects/p/procedures/Untitled.md"),
        ),
    )
    .toBe("---\nactive: false\nnodes:\n  trigger: {trigger: manual}\n---\n");

  await panel.getByRole("switch", "Active").tap();
  await expect
    .poll(() => disk.read("projects/p/procedures/Untitled.md"))
    .toBe("---\nactive: true\nnodes:\n  trigger: {trigger: manual}\n---\n");
});

test("the run button stops the run while one is going, skipping the steps after, and the trash button deletes the file once its name is typed", async ({
  app,
  screen,
  api,
  sandbox,
  disk,
}) => {
  await api.request("PUT", "/api/profiles", {
    from: "tester",
    agentCommands: { claude: "sleep 60" },
  });
  await mkdir(join(sandbox.projectsDir, "p", "procedures"), {
    recursive: true,
  });
  await writeFile(
    join(sandbox.projectsDir, "p", "procedures", "nightly.md"),
    "---\nactive: false\nnodes:\n  trigger: {trigger: manual}\n  one: {after: [trigger], automation: first}\n  two: {after: [one], automation: second}\n---\n",
  );

  await app.open("/");
  await screen.getByRole("button", "Procedures").tap();
  await screen.getByRole("option", "nightly").tap();
  const panel = screen.getByRole("tabpanel", "nightly");
  await panel.getByRole("button", "Run").tap();
  await expect(panel.getByRole("button", "Run")).toHaveCount(0);
  await panel.getByRole("button", "Stop").tap();
  await expect(panel.getByRole("button", "Stop")).toHaveCount(0);
  await expect(panel.getByRole("button", "Run")).toBeVisible();
  const { runs } = await api.request("GET", "/api/procedures");
  expect(runs[0].outcome).not.toBe("running");
  expect(runs[0].steps[2].outcome).toBe("skipped");

  await panel.getByRole("button", "Delete Procedure").tap();
  const confirm = screen.getByRole("dialog", "Delete nightly?");
  await expect(confirm.getByRole("button", "Delete Procedure")).toBeDisabled();
  await confirm.getByLabel("Type nightly to confirm").fill("nightly");
  await confirm.getByRole("button", "Delete Procedure").tap();
  await expect
    .poll(() => disk.exists("projects/p/procedures/nightly.md"))
    .toBe(false);
  await expect(screen.getByRole("tabpanel", "nightly")).toHaveCount(0);
});

test("the diagram's add button offers a schedule by its unit, shown on the node as a row with its number and unit, and written to the file", async ({
  app,
  screen,
  disk,
}) => {
  await app.open("/");
  await screen.getByRole("button", "Options for Procedures").tap();
  await screen.getByRole("menuitem", "New Procedure").tap();

  const panel = screen.getByRole("tabpanel", "Untitled");
  await panel.getByRole("button", "Add Node").tap();
  await screen.getByRole("menuitem", "Schedule").tap();
  await screen.getByRole("menuitem", "Hour").tap();
  const node = panel.getByRole("complementary", "Node");
  await expect(node.getByRole("spinbutton", "Schedule")).toHaveValue("1");
  await node.getByRole("button", "Increase Schedule").tap();
  await expect
    .poll(() =>
      disk
        .exists("projects/p/procedures/Untitled.md")
        .then(
          (there) => there && disk.read("projects/p/procedures/Untitled.md"),
        ),
    )
    .toContain("every: 2h");

  await expect(node.getByText("Latest run")).toHaveCount(0);
  await node.getByRole("button", "Remove Node").tap();
  await expect(panel.getByRole("complementary", "Node")).toHaveCount(0);
  await expect
    .poll(() => disk.read("projects/p/procedures/Untitled.md"))
    .not.toContain("every");
});
