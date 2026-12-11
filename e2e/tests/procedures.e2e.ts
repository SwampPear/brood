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
  await panel.getByRole("button", "Add Trigger").tap();
  await panel.getByRole("button", "Add Automation").tap();
  await panel.getByRole("button", "Add Automation").tap();
  await panel.getByRole("complementary", "Node").getByRole("button", "Automation").tap();
  await screen.getByRole("menuitemradio", "second").tap();
  await panel.getByRole("button", "Save").tap();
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

  await panel.getByRole("button", "Run Now").tap();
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
  await panel.getByRole("button", "Add Automation").tap();
  await panel.getByRole("button", "Add Trigger").tap();
  await panel.getByLabel("automation node").tap();
  await panel.getByRole("checkbox", "trigger").check();
  await panel.getByRole("button", "Save").tap();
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
  await expect(panel.getByRole("button", "Add Automation")).toBeVisible();
  await expect(panel.getByRole("button", "Add Agent Step")).toHaveCount(0);
  await expect(panel.getByText("Add a trigger")).toHaveCount(0);
  await expect(panel.getByText("Not run yet")).toHaveCount(0);
});
