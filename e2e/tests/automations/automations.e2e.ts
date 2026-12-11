import { mkdir, rm, writeFile } from "node:fs/promises";
import { join } from "node:path";
import { expect } from "e2e";
import { test } from "../../fixtures/brood.ts";

// Claude's line stands in for the agent: it appends the instructions it was handed to a file, so the test reads the order the steps ran in. Each step runs one of two saved agents, told first and second.
test.beforeEach(async ({ api, sandbox }) => {
  await api.createProfile("tester");
  await api.createProject("p");
  await api.request("PUT", "/api/profiles", {
    from: "tester",
    terminalAgentCommands: { claude: `printf '%s\\n' "$BROOD_TASK" >> order.txt` },
  });
  const agents = join(sandbox.projectsDir, "p", "agents");
  await mkdir(agents, { recursive: true });
  for (const name of ["first", "second"])
    await writeFile(
      join(agents, `${name}.md`),
      `---\nterminalAgent: claude\n---\n${name}\n`,
    );
});

test("a two-step automation built on the page is saved as a file, and running it runs each step after the one before", async ({
  app,
  screen,
  disk,
}) => {
  await app.open("/");
  await screen.getByRole("button", "Options for Automations").tap();
  await screen.getByRole("menuitem", "New Automation").tap();

  const panel = screen.getByRole("tabpanel", "Untitled");
  await panel.getByRole("button", "Add Node").tap();
  await screen.getByRole("menuitem", "Manual").tap();
  await panel.getByRole("button", "Add Node").tap();
  await screen.getByRole("menuitem", "Agent").tap();
  await panel.getByRole("button", "Add Node").tap();
  await screen.getByRole("menuitem", "Agent").tap();
  await panel
    .getByLabel("agent 2 node")
    .getByRole("button", "Agent")
    .tap();
  await screen.getByRole("menuitemradio", "second").tap();
  await expect
    .poll(() =>
      disk
        .exists("projects/p/automations/Untitled.md")
        .then(
          (there) => there && disk.read("projects/p/automations/Untitled.md"),
        ),
    )
    .toBe(
      "---\nactive: false\nnodes:\n  trigger: {trigger: manual}\n  agent: {after: [trigger], agent: first}\n  agent 2: {after: [agent], agent: second}\n---\n",
    );

  await panel.getByRole("button", "Run").tap();
  await expect
    .poll(() =>
      disk
        .exists("projects/p/order.txt")
        .then((there) => there && disk.read("projects/p/order.txt")),
    )
    .toBe("first\nsecond\n");
  await expect(panel.getByLabel("agent 2 node, ended")).toBeVisible();
});

test("New Automation opens an Untitled automation at once, and a step can be made to come after another by dragging a link to it", async ({
  app,
  screen,
  disk,
}) => {
  await app.open("/");
  await screen.getByRole("button", "Options for Automations").tap();
  await screen.getByRole("menuitem", "New Automation").tap();
  await expect(screen.getByRole("tab", "Untitled")).toHaveAttribute(
    "aria-selected",
    "true",
  );

  const panel = screen.getByRole("tabpanel", "Untitled");
  await panel.getByRole("button", "Add Node").tap();
  await screen.getByRole("menuitem", "Agent").tap();
  await panel.getByRole("button", "Add Node").tap();
  await screen.getByRole("menuitem", "Manual").tap();
  await panel
    .getByLabel("Link from trigger")
    .dragTo(panel.getByLabel("Link to agent"));
  await expect
    .poll(() =>
      disk
        .exists("projects/p/automations/Untitled.md")
        .then(
          (there) => there && disk.read("projects/p/automations/Untitled.md"),
        ),
    )
    .toContain("agent: {after: [trigger], agent: first}");
});

test("the page offers no agent step, and an empty diagram says nothing", async ({
  app,
  screen,
}) => {
  await app.open("/");
  await screen.getByRole("button", "Options for Automations").tap();
  await screen.getByRole("menuitem", "New Automation").tap();
  const panel = screen.getByRole("tabpanel", "Untitled");
  await panel.getByRole("button", "Add Node").tap();
  await expect(screen.getByRole("menuitem", "Agent")).toBeVisible();
  await expect(screen.getByRole("menuitem", "Agent Step")).toHaveCount(0);
  await expect(panel.getByText("Add a trigger")).toHaveCount(0);
  await expect(panel.getByText("Not run yet")).toHaveCount(0);
});

test("an automation saves itself: the page has no Save button, and a change to a saved one is written to its file", async ({
  app,
  screen,
  disk,
}) => {
  await app.open("/");
  await screen.getByRole("button", "Options for Automations").tap();
  await screen.getByRole("menuitem", "New Automation").tap();

  const panel = screen.getByRole("tabpanel", "Untitled");
  await expect(panel.getByRole("button", "Save")).toHaveCount(0);
  await panel.getByRole("button", "Add Node").tap();
  await screen.getByRole("menuitem", "Manual").tap();
  await expect
    .poll(() =>
      disk
        .exists("projects/p/automations/Untitled.md")
        .then(
          (there) => there && disk.read("projects/p/automations/Untitled.md"),
        ),
    )
    .toBe("---\nactive: false\nnodes:\n  trigger: {trigger: manual}\n---\n");

  await panel.getByRole("switch", "Active").tap();
  await expect
    .poll(() => disk.read("projects/p/automations/Untitled.md"))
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
    terminalAgentCommands: { claude: "sleep 60" },
  });
  await mkdir(join(sandbox.projectsDir, "p", "automations"), {
    recursive: true,
  });
  await writeFile(
    join(sandbox.projectsDir, "p", "automations", "nightly.md"),
    "---\nactive: false\nnodes:\n  one: {agent: first}\n  two: {after: [one], agent: second}\n---\n",
  );

  await app.open("/");
  await screen.getByRole("button", "Automations").tap();
  await screen.getByRole("option", "nightly").tap();
  const panel = screen.getByRole("tabpanel", "nightly");
  await panel.getByRole("button", "Run").tap();
  await expect(panel.getByRole("button", "Run")).toHaveCount(0);
  await panel.getByRole("button", "Stop").tap();
  await expect(panel.getByRole("button", "Stop")).toHaveCount(0);
  await expect(panel.getByRole("button", "Run")).toBeVisible();
  const { runs } = await api.request("GET", "/api/automations");
  expect(runs[0].outcome).not.toBe("running");
  expect(runs[0].steps[1].outcome).toBe("skipped");

  await panel.getByRole("button", "Delete Automation").tap();
  const confirm = screen.getByRole("dialog", "Delete nightly?");
  await expect(confirm.getByRole("button", "Delete Automation")).toBeDisabled();
  await confirm.getByLabel("Type nightly to confirm").fill("nightly");
  await confirm.getByRole("button", "Delete Automation").tap();
  await expect
    .poll(() => disk.exists("projects/p/automations/nightly.md"))
    .toBe(false);
  await expect(screen.getByRole("tabpanel", "nightly")).toHaveCount(0);
});

test("the diagram's add button offers a schedule by its unit, edited on the node itself with its name, and removed there, each written to the file", async ({
  app,
  screen,
  disk,
}) => {
  await app.open("/");
  await screen.getByRole("button", "Options for Automations").tap();
  await screen.getByRole("menuitem", "New Automation").tap();

  const panel = screen.getByRole("tabpanel", "Untitled");
  await panel.getByRole("button", "Add Node").tap();
  await screen.getByRole("menuitem", "Schedule").tap();
  await screen.getByRole("menuitem", "Hour").tap();
  const node = panel.getByLabel("trigger node");
  await expect(node.getByRole("spinbutton", "Schedule")).toHaveValue("1");
  await node.getByRole("button", "Increase Schedule").tap();
  await expect
    .poll(() =>
      disk
        .exists("projects/p/automations/Untitled.md")
        .then(
          (there) => there && disk.read("projects/p/automations/Untitled.md"),
        ),
    )
    .toContain("every: 2h");

  await expect(panel.getByRole("complementary", "Node")).toHaveCount(0);
  await node.getByRole("textbox", "Node name").fill("nightly");
  await node.getByRole("textbox", "Node name").press("Enter");
  await expect
    .poll(() => disk.read("projects/p/automations/Untitled.md"))
    .toContain("nightly: {trigger: {every: 2h}}");
  await panel
    .getByLabel("nightly node")
    .getByRole("button", "Remove Node")
    .tap();
  await expect(panel.getByLabel("nightly node")).toHaveCount(0);
  await expect
    .poll(() => disk.read("projects/p/automations/Untitled.md"))
    .not.toContain("every");
});

test("the Agents button shows each step's agent in a tab of its own as it works, and nothing typed there reaches it", async ({
  app,
  screen,
  browser,
  api,
  sandbox,
}) => {
  await api.request("PUT", "/api/profiles", {
    from: "tester",
    terminalAgentCommands: { claude: `echo "agent on $BROOD_TASK"; sleep 2` },
  });
  await mkdir(join(sandbox.projectsDir, "p", "automations"), {
    recursive: true,
  });
  await writeFile(
    join(sandbox.projectsDir, "p", "automations", "nightly.md"),
    "---\nactive: false\nnodes:\n  one: {agent: first}\n  two: {after: [one], agent: second}\n---\n",
  );

  await app.open("/");
  await screen.getByRole("button", "Automations").tap();
  await screen.getByRole("option", "nightly").tap();
  const panel = screen.getByRole("tabpanel", "nightly");
  await panel.getByRole("button", "Terminal Agents").tap();
  await expect(panel.getByText("No terminal agent has started work yet.")).toBeVisible();

  await panel.getByRole("button", "Run").tap();
  await expect(panel.getByRole("tab", "one")).toHaveAttribute(
    "aria-selected",
    "true",
  );
  const one = panel.getByRole("tabpanel", "one terminal agent");
  await expect(one).toContainText("agent on first");
  await one.click();
  await browser.keyboard.type("typed-by-the-watcher");

  await expect(panel.getByRole("tab", "two")).toHaveAttribute(
    "aria-selected",
    "true",
  );
  await expect(panel.getByRole("tabpanel", "two terminal agent")).toContainText(
    "agent on second",
  );
  await panel.getByRole("tab", "one").tap();
  await expect(one).toContainText("this terminal agent has finished");
  await expect(one).not.toContainText("typed-by-the-watcher");
});

test("the Agents button opened after a step has ended still shows what its agent said", async ({
  app,
  screen,
  api,
  sandbox,
}) => {
  await api.request("PUT", "/api/profiles", {
    from: "tester",
    terminalAgentCommands: { claude: `echo "agent on $BROOD_TASK"` },
  });
  await mkdir(join(sandbox.projectsDir, "p", "automations"), {
    recursive: true,
  });
  await writeFile(
    join(sandbox.projectsDir, "p", "automations", "nightly.md"),
    "---\nactive: false\nnodes:\n  one: {agent: first}\n---\n",
  );

  await app.open("/");
  await screen.getByRole("button", "Automations").tap();
  await screen.getByRole("option", "nightly").tap();
  const panel = screen.getByRole("tabpanel", "nightly");
  await panel.getByRole("button", "Run").tap();
  await expect
    .poll(async () => {
      const { runs } = await api.request("GET", "/api/automations");
      return runs[0]?.outcome;
    })
    .toBe("ended");

  await panel.getByRole("button", "Terminal Agents").tap();
  const one = panel.getByRole("tabpanel", "one terminal agent");
  await expect(one).toContainText("agent on first");
  await expect(one).toContainText("this terminal agent has finished");
});

const TWO_NODES =
  "---\nactive: false\nnodes:\n  one: {agent: first}\n  two: {after: [one], agent: second}\n---\n";

async function writeAutomation(
  projectsDir: string,
  name: string,
  text: string,
) {
  await mkdir(join(projectsDir, "p", "automations"), { recursive: true });
  await writeFile(join(projectsDir, "p", "automations", `${name}.md`), text);
}

test("an automation's title is a field that renames it: a draft at once, a saved one with its file, and not onto a name taken", async ({
  app,
  screen,
  sandbox,
  disk,
}) => {
  await writeAutomation(sandbox.projectsDir, "taken", TWO_NODES);

  await app.open("/");
  await screen.getByRole("button", "Options for Automations").tap();
  await screen.getByRole("menuitem", "New Automation").tap();
  await screen.getByRole("textbox", "Automation name").fill("nightly");
  await screen.getByRole("textbox", "Automation name").press("Enter");
  const panel = screen.getByRole("tabpanel", "nightly");
  await expect(panel.getByRole("textbox", "Automation name")).toHaveValue(
    "nightly",
  );
  expect(await disk.exists("projects/p/automations/nightly.md")).toBe(false);
  await panel.getByRole("switch", "Active").tap();
  await expect
    .poll(() => disk.exists("projects/p/automations/nightly.md"))
    .toBe(true);

  await panel.getByRole("textbox", "Automation name").fill("taken");
  await panel.getByRole("textbox", "Automation name").press("Enter");
  await expect(panel.getByRole("alert")).toHaveText("taken is taken.");
  await panel.getByRole("textbox", "Automation name").fill("weekly");
  await panel.getByRole("textbox", "Automation name").press("Enter");
  await expect
    .poll(() => disk.exists("projects/p/automations/weekly.md"))
    .toBe(true);
  expect(await disk.exists("projects/p/automations/nightly.md")).toBe(false);
  await expect(screen.getByRole("tab", "weekly")).toHaveAttribute(
    "aria-selected",
    "true",
  );
});

test("a change made to an open automation's file elsewhere shows on the page, and a file that cannot run says why and is not run", async ({
  app,
  screen,
  sandbox,
  api,
}) => {
  await writeAutomation(sandbox.projectsDir, "nightly", TWO_NODES);

  await app.open("/");
  await screen.getByRole("button", "Automations").tap();
  await screen.getByRole("option", "nightly").tap();
  const panel = screen.getByRole("tabpanel", "nightly");
  await expect(panel.getByLabel("two node")).toBeVisible();

  await writeAutomation(
    sandbox.projectsDir,
    "nightly",
    "---\nactive: false\nnodes:\n  one: {agent: first}\n  later: {after: [one], agent: second}\n---\n",
  );
  await expect(panel.getByLabel("later node")).toBeVisible();
  await expect(panel.getByLabel("two node")).toHaveCount(0);

  await writeAutomation(
    sandbox.projectsDir,
    "nightly",
    "---\nactive: false\nnodes:\n  one: {after: [ghost], agent: first}\n---\n",
  );
  await expect(panel.getByRole("alert")).toHaveText(
    '"one" comes after "ghost", which is no node of this automation.',
  );
  await panel.getByRole("button", "Run").tap();
  await expect(panel.getByRole("alert")).toHaveCount(2);
  const { runs } = await api.request("GET", "/api/automations");
  expect(runs).toEqual([]);
});

test("a node renamed on its card keeps its links, and a name another node has is not taken", async ({
  app,
  screen,
  sandbox,
  disk,
}) => {
  await writeAutomation(sandbox.projectsDir, "nightly", TWO_NODES);

  await app.open("/");
  await screen.getByRole("button", "Automations").tap();
  await screen.getByRole("option", "nightly").tap();
  const panel = screen.getByRole("tabpanel", "nightly");
  const name = panel.getByLabel("one node").getByRole("textbox", "Node name");
  await name.fill("two");
  await expect(name).toHaveAttribute("aria-invalid", "true");
  await name.press("Enter");
  await expect(name).toHaveValue("one");

  await name.fill("first step");
  await name.press("Enter");
  await expect
    .poll(() => disk.read("projects/p/automations/nightly.md"))
    .toBe(
      "---\nactive: false\nnodes:\n  first step: {agent: first}\n  two: {after: [first step], agent: second}\n---\n",
    );
  await expect(panel.getByLabel("first step node")).toBeVisible();
});

test("a project with no agents offers no agent step to add", async ({
  app,
  screen,
  sandbox,
}) => {
  await rm(join(sandbox.projectsDir, "p", "agents"), { recursive: true });

  await app.open("/");
  await screen.getByRole("button", "Options for Automations").tap();
  await screen.getByRole("menuitem", "New Automation").tap();
  await screen
    .getByRole("tabpanel", "Untitled")
    .getByRole("button", "Add Node")
    .tap();
  await expect(screen.getByRole("menuitem", "Manual")).toBeVisible();
  await expect(screen.getByRole("menuitem", "Agent")).toHaveAttribute(
    "aria-disabled",
    "true",
  );
});

test("a step whose agent hands off starts the next at once, and the Agents pane shows the note each handed on", async ({
  app,
  screen,
  api,
  sandbox,
}) => {
  await api.request("PUT", "/api/profiles", {
    from: "tester",
    terminalAgentCommands: {
      claude: `curl -s "$BROOD_A2A_URL/handoff" -d "{\\"note\\": \\"done with $BROOD_TASK\\"}"; sleep 60`,
    },
  });
  await writeAutomation(sandbox.projectsDir, "nightly", TWO_NODES);

  await app.open("/");
  await screen.getByRole("button", "Automations").tap();
  await screen.getByRole("option", "nightly").tap();
  const panel = screen.getByRole("tabpanel", "nightly");
  await panel.getByRole("button", "Terminal Agents").tap();
  await panel.getByRole("button", "Run").tap();

  await expect(panel.getByLabel("two handed off")).toHaveText(
    "done with second",
  );
  await panel.getByRole("tab", "one").tap();
  await expect(panel.getByLabel("one handed off")).toHaveText(
    "done with first",
  );
  await expect(panel.getByRole("button", "Run")).toBeVisible();
});

test("a step set on its card to choose what continues is written to the file, and running it starts only the step its agent chose", async ({
  app,
  screen,
  api,
  sandbox,
  disk,
}) => {
  // The choosing step's hand-off names two; a step given nothing to choose is refused that one and takes the plain one after it.
  await api.request("PUT", "/api/profiles", {
    from: "tester",
    terminalAgentCommands: {
      claude: `curl -s "$BROOD_A2A_URL/handoff" -d "{\\"note\\": \\"done with $BROOD_TASK\\", \\"next\\": [\\"two\\"]}"; curl -s "$BROOD_A2A_URL/handoff" -d "{\\"note\\": \\"done with $BROOD_TASK\\"}"; sleep 60`,
    },
  });
  await writeAutomation(
    sandbox.projectsDir,
    "nightly",
    "---\nactive: false\nnodes:\n  one: {agent: first}\n  two: {after: [one], agent: second}\n  three: {after: [one], agent: second}\n---\n",
  );

  await app.open("/");
  await screen.getByRole("button", "Automations").tap();
  await screen.getByRole("option", "nightly").tap();
  const panel = screen.getByRole("tabpanel", "nightly");
  const choose = panel
    .getByLabel("one node")
    .getByRole("button", "Choose What Continues");
  await expect(choose).toHaveAttribute("aria-pressed", "false");
  await choose.tap();
  await expect(choose).toHaveAttribute("aria-pressed", "true");
  await expect
    .poll(() => disk.read("projects/p/automations/nightly.md"))
    .toBe(
      "---\nactive: false\nnodes:\n  one: {agent: first, choose: true}\n  two: {after: [one], agent: second}\n  three: {after: [one], agent: second}\n---\n",
    );

  await panel.getByRole("button", "Run").tap();
  await expect(panel.getByLabel("three node, not chosen")).toBeVisible();
  await expect(panel.getByLabel("two node, ended")).toBeVisible();
  const { runs } = await api.request("GET", "/api/automations");
  expect(runs[0].outcome).toBe("ended");
  expect(runs[0].steps[0].chose).toEqual(["two"]);

  await panel.getByRole("button", "Terminal Agents").tap();
  await panel.getByRole("tab", "one").tap();
  await expect(panel.getByLabel("one chose")).toHaveText("Continues with two");
});
