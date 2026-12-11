import { mkdir, rm, writeFile } from "node:fs/promises";
import { join } from "node:path";
import { expect } from "e2e";
import { test } from "../fixtures/brood.ts";

// Claude's line stands in for the terminal agent: it writes the instructions it was handed where the test can read them, and exits.
test.beforeEach(async ({ api }) => {
  await api.createProfile("tester");
  await api.createProject("p");
  await api.request("PUT", "/api/profiles", {
    from: "tester",
    terminalAgentCommands: { claude: `printf '%s' "$BROOD_TASK" > ran.txt` },
  });
});

test("an agent made on the page is saved as a file, and running it hands its terminal agent the instructions", async ({
  app,
  screen,
  disk,
}) => {
  await app.open("/");
  await screen.getByRole("button", "Options for Agents").tap();
  await screen.getByRole("menuitem", "New Agent").tap();

  const panel = screen.getByRole("tabpanel", "Untitled");
  await panel.getByLabel("Instructions").fill("Sort the tickets.");
  await expect
    .poll(() =>
      disk
        .exists("projects/p/agents/Untitled.md")
        .then(
          (there) => there && disk.read("projects/p/agents/Untitled.md"),
        ),
    )
    .toBe("---\nterminalAgent: claude\n---\n\nSort the tickets.\n");

  await panel.getByRole("button", "Run").tap();
  await expect
    .poll(() =>
      disk
        .exists("projects/p/ran.txt")
        .then((there) => there && disk.read("projects/p/ran.txt")),
    )
    .toBe("Sort the tickets.");
  await expect(panel.getByRole("list", "Runs")).toHaveCount(0);
});

test("New Agent opens an Untitled agent at once, numbered past a name already taken", async ({
  app,
  screen,
  sandbox,
}) => {
  await mkdir(join(sandbox.projectsDir, "p", "agents"), {
    recursive: true,
  });
  await writeFile(
    join(sandbox.projectsDir, "p", "agents", "Untitled.md"),
    "---\nterminalAgent: claude\n---\nhi\n",
  );

  await app.open("/");
  await screen.getByRole("button", "Options for Agents").tap();
  await screen.getByRole("menuitem", "New Agent").tap();
  await expect(screen.getByRole("dialog")).toHaveCount(0);
  await expect(screen.getByRole("tab", "Untitled 2")).toHaveAttribute(
    "aria-selected",
    "true",
  );

  await screen.getByRole("button", "Options for Agents").tap();
  await screen.getByRole("menuitem", "New Agent").tap();
  await expect(screen.getByRole("tab", "Untitled 3")).toHaveAttribute(
    "aria-selected",
    "true",
  );
});

test("a draft cannot take a saved agent's name in another case, and so cannot save over it", async ({
  app,
  screen,
  sandbox,
  disk,
}) => {
  await mkdir(join(sandbox.projectsDir, "p", "agents"), {
    recursive: true,
  });
  await writeFile(
    join(sandbox.projectsDir, "p", "agents", "Triage.md"),
    "---\nterminalAgent: claude\n---\nhi\n",
  );

  await app.open("/");
  await screen.getByRole("button", "Options for Agents").tap();
  await screen.getByRole("menuitem", "New Agent").tap();
  const panel = screen.getByRole("tabpanel", "Untitled");
  await panel.getByRole("textbox", "Agent name").fill("triage");
  await panel.getByRole("textbox", "Agent name").press("Enter");
  await expect(panel.getByRole("alert")).toHaveText("triage is taken.");
  expect(await disk.read("projects/p/agents/Triage.md")).toBe(
    "---\nterminalAgent: claude\n---\nhi\n",
  );
});

test("a change made to an open agent's file elsewhere shows on the page when nothing there is unsaved", async ({
  app,
  screen,
  sandbox,
}) => {
  await mkdir(join(sandbox.projectsDir, "p", "agents"), {
    recursive: true,
  });
  const file = join(sandbox.projectsDir, "p", "agents", "triage.md");
  await writeFile(file, "---\nterminalAgent: claude\n---\nSort the tickets.\n");

  await app.open("/");
  await screen.getByRole("button", "Agents").tap();
  await screen.getByRole("option", "triage").tap();
  const panel = screen.getByRole("tabpanel", "triage");
  await expect(panel.getByLabel("Instructions")).toHaveValue(
    "Sort the tickets.",
  );

  await writeFile(file, "---\nterminalAgent: claude\n---\nClose the stale ones.\n");
  await expect(panel.getByLabel("Instructions")).toHaveValue(
    "Close the stale ones.",
  );
});

test("an agent's title is a field that renames it: a draft at once, a saved one with its file, and not onto a name taken", async ({
  app,
  screen,
  sandbox,
  disk,
}) => {
  await mkdir(join(sandbox.projectsDir, "p", "agents"), {
    recursive: true,
  });
  await writeFile(
    join(sandbox.projectsDir, "p", "agents", "taken.md"),
    "---\nterminalAgent: claude\n---\nhi\n",
  );

  await app.open("/");
  await screen.getByRole("button", "Options for Agents").tap();
  await screen.getByRole("menuitem", "New Agent").tap();

  await expect(screen.getByRole("textbox", "Agent name")).toHaveValue(
    "Untitled",
  );
  await screen.getByRole("textbox", "Agent name").fill("triage");
  await screen.getByRole("textbox", "Agent name").press("Enter");
  const panel = screen.getByRole("tabpanel", "triage");
  await expect(panel.getByRole("textbox", "Agent name")).toHaveValue(
    "triage",
  );
  await panel.getByLabel("Instructions").fill("Sort the tickets.");
  await expect
    .poll(() => disk.exists("projects/p/agents/triage.md"))
    .toBe(true);

  await panel.getByRole("textbox", "Agent name").fill("taken");
  await panel.getByRole("textbox", "Agent name").press("Enter");
  await expect(panel.getByRole("alert")).toHaveText("taken is taken.");
  await panel.getByRole("textbox", "Agent name").fill("sorting");
  await panel.getByRole("textbox", "Agent name").press("Enter");
  await expect
    .poll(() => disk.exists("projects/p/agents/sorting.md"))
    .toBe(true);
  expect(await disk.exists("projects/p/agents/triage.md")).toBe(false);
  await expect(screen.getByRole("tab", "sorting")).toHaveAttribute(
    "aria-selected",
    "true",
  );
});

test("a file written by hand that cannot run says why on the page", async ({
  app,
  screen,
  sandbox,
}) => {
  await mkdir(join(sandbox.projectsDir, "p", "agents"), {
    recursive: true,
  });
  await writeFile(
    join(sandbox.projectsDir, "p", "agents", "broken.md"),
    "---\nterminalAgent: nobody\n---\nhi\n",
  );

  await app.open("/");
  await screen.getByRole("button", "Agents").tap();
  await screen.getByRole("option", "broken").tap();
  await expect(
    screen.getByRole("tabpanel", "broken").getByRole("alert"),
  ).toHaveText('Its agent "nobody" is not one brood runs.');
});

test("the agents folder lists each agent, which opens in one tab of its own, and the notes tree leaves the folder out", async ({
  app,
  screen,
  sandbox,
}) => {
  await mkdir(join(sandbox.projectsDir, "p", "agents"), {
    recursive: true,
  });
  await writeFile(
    join(sandbox.projectsDir, "p", "agents", "triage.md"),
    "---\nterminalAgent: claude\n---\nSort the tickets.\n",
  );

  await writeFile(join(sandbox.projectsDir, "p", "plan.md"), "# plan\n");

  await app.open("/");
  await expect(screen.getByRole("treeitem", "plan.md")).toBeVisible();
  await expect(screen.getByRole("treeitem", "agents")).toHaveCount(0);
  await screen.getByRole("button", "Agents").tap();
  await screen.getByRole("option", "triage").tap();
  await expect(screen.getByRole("tab", "triage")).toHaveAttribute(
    "aria-selected",
    "true",
  );
  await expect(screen.getByRole("option", "triage")).toHaveAttribute(
    "aria-selected",
    "true",
  );

  await screen.getByRole("button", "New tab").click();
  await screen.getByRole("menuitem", "Terminal").click();
  await screen.getByRole("option", "triage").tap();
  await expect(screen.getByRole("tab", "triage")).toHaveCount(1);
  await expect(screen.getByRole("tab", "triage")).toHaveAttribute(
    "aria-selected",
    "true",
  );
});

test("an agent's page offers no Active switch and no triggers, since only an automation starts one on a schedule", async ({
  app,
  screen,
  disk,
}) => {
  await app.open("/");
  await screen.getByRole("button", "Options for Agents").tap();
  await screen.getByRole("menuitem", "New Agent").tap();

  const panel = screen.getByRole("tabpanel", "Untitled");
  await panel.getByLabel("Instructions").fill("Sort the tickets.");
  await expect(panel.getByRole("switch", "Active")).toHaveCount(0);
  await expect(panel.getByRole("button", "Add Trigger")).toHaveCount(0);
  await expect
    .poll(() =>
      disk
        .exists("projects/p/agents/Untitled.md")
        .then(
          (there) => there && disk.read("projects/p/agents/Untitled.md"),
        ),
    )
    .toBe("---\nterminalAgent: claude\n---\n\nSort the tickets.\n");
});

test("the Terminal Agent select at the foot of the instructions picks the terminal agent, and saving writes it to its file", async ({
  app,
  screen,
  sandbox,
  disk,
}) => {
  await mkdir(join(sandbox.projectsDir, "p", "agents"), {
    recursive: true,
  });
  await writeFile(
    join(sandbox.projectsDir, "p", "agents", "triage.md"),
    "---\nterminalAgent: claude\n---\nSort the tickets.\n",
  );

  await app.open("/");
  await screen.getByRole("button", "Agents").tap();
  await screen.getByRole("option", "triage").tap();

  const panel = screen.getByRole("tabpanel", "triage");
  await expect(panel.getByLabel("Instructions")).toHaveValue(
    "Sort the tickets.",
  );
  await panel.getByRole("button", "Terminal Agent").tap();
  await screen.getByRole("menuitemradio", "Codex").tap();
  await expect
    .poll(() => disk.read("projects/p/agents/triage.md"))
    .toContain("terminalAgent: codex");
});

test("a file that still gives itself a schedule says to make an automation, and saving it on the page writes the schedule out of its file", async ({
  app,
  screen,
  sandbox,
  disk,
}) => {
  await mkdir(join(sandbox.projectsDir, "p", "agents"), {
    recursive: true,
  });
  await writeFile(
    join(sandbox.projectsDir, "p", "agents", "triage.md"),
    "---\nactive: true\nagent: claude\ntriggers:\n  - every: 30m\n---\nSort the tickets.\n",
  );

  await app.open("/");
  await screen.getByRole("button", "Agents").tap();
  await screen.getByRole("option", "triage").tap();

  const panel = screen.getByRole("tabpanel", "triage");
  await expect(panel.getByRole("alert")).toContainText(
    "make an automation whose trigger starts it",
  );
  await panel.getByLabel("Instructions").fill("Sort the tickets again.");
  await expect
    .poll(() => disk.read("projects/p/agents/triage.md"))
    .toBe("---\nterminalAgent: claude\n---\n\nSort the tickets again.\n");
  await expect(panel.getByRole("alert")).toHaveCount(0);
});

test("the run button stops the run while one is going, and runs it again once it has ended", async ({
  app,
  screen,
  api,
  sandbox,
}) => {
  await api.request("PUT", "/api/profiles", {
    from: "tester",
    terminalAgentCommands: { claude: "sleep 60" },
  });
  await mkdir(join(sandbox.projectsDir, "p", "agents"), {
    recursive: true,
  });
  await writeFile(
    join(sandbox.projectsDir, "p", "agents", "triage.md"),
    "---\nterminalAgent: claude\n---\nSort the tickets.\n",
  );

  await app.open("/");
  await screen.getByRole("button", "Agents").tap();
  await screen.getByRole("option", "triage").tap();
  const panel = screen.getByRole("tabpanel", "triage");
  await panel.getByRole("button", "Run").tap();
  await expect(panel.getByRole("button", "Run")).toHaveCount(0);
  await panel.getByRole("button", "Stop").tap();
  await expect(panel.getByRole("button", "Stop")).toHaveCount(0);
  await expect(panel.getByRole("button", "Run")).toBeVisible();
  const { runs } = await api.request("GET", "/api/agents");
  expect(runs.map((run: { outcome: string }) => run.outcome)).not.toContain(
    "running",
  );
});

test("the trash button deletes an agent's file once its name is typed to confirm", async ({
  app,
  screen,
  sandbox,
  disk,
}) => {
  await mkdir(join(sandbox.projectsDir, "p", "agents"), {
    recursive: true,
  });
  await writeFile(
    join(sandbox.projectsDir, "p", "agents", "triage.md"),
    "---\nterminalAgent: claude\n---\nSort the tickets.\n",
  );

  await app.open("/");
  await screen.getByRole("button", "Agents").tap();
  await screen.getByRole("option", "triage").tap();
  await screen
    .getByRole("tabpanel", "triage")
    .getByRole("button", "Delete Agent")
    .tap();
  const confirm = screen.getByRole("dialog", "Delete triage?");
  await expect(confirm.getByRole("button", "Delete Agent")).toBeDisabled();
  await confirm.getByLabel("Type triage to confirm").fill("triage");
  await confirm.getByRole("button", "Delete Agent").tap();
  await expect
    .poll(() => disk.exists("projects/p/agents/triage.md"))
    .toBe(false);
  await expect(screen.getByRole("tabpanel", "triage")).toHaveCount(0);
});

test("running an agent marks the project's folder as trusted in Claude Code's state, so its terminal agent is not asked", async ({
  app,
  screen,
  sandbox,
  disk,
}) => {
  await writeFile(join(sandbox.root, "claude.json"), '{"numStartups": 3}');
  await mkdir(join(sandbox.projectsDir, "p", "agents"), {
    recursive: true,
  });
  await writeFile(
    join(sandbox.projectsDir, "p", "agents", "triage.md"),
    "---\nterminalAgent: claude\n---\nSort the tickets.\n",
  );

  await app.open("/");
  await screen.getByRole("button", "Agents").tap();
  await screen.getByRole("option", "triage").tap();
  await screen.getByRole("tabpanel", "triage").getByRole("button", "Run").tap();
  await expect.poll(() => disk.exists("projects/p/ran.txt")).toBe(true);
  const state = JSON.parse(await disk.read("claude.json"));
  expect(state.numStartups).toBe(3);
  expect(
    Object.entries(state.projects).filter(
      ([folder, project]) =>
        folder.endsWith("/projects/p") &&
        (project as { hasTrustDialogAccepted: boolean }).hasTrustDialogAccepted,
    ).length,
  ).toBeGreaterThan(0);
});

test("a model chosen for an agent is written to its file and handed to its terminal agent, and changing the terminal agent drops it", async ({
  app,
  api,
  screen,
  sandbox,
  disk,
}) => {
  await api.request("PUT", "/api/profiles", {
    from: "tester",
    terminalAgentCommands: {
      claude: `printf '%s on %s' "$BROOD_TASK" "$BROOD_MODEL" > ran.txt`,
    },
  });
  await mkdir(join(sandbox.projectsDir, "p", "agents"), {
    recursive: true,
  });
  await writeFile(
    join(sandbox.projectsDir, "p", "agents", "triage.md"),
    "---\nterminalAgent: claude\nmodel: one-not-offered\n---\nSort the tickets.\n",
  );

  await app.open("/");
  await screen.getByRole("button", "Agents").tap();
  await screen.getByRole("option", "triage").tap();

  const panel = screen.getByRole("tabpanel", "triage");
  await expect(panel.getByRole("button", "Model")).toHaveText(
    "one-not-offered",
  );
  await panel.getByRole("button", "Model").tap();
  await screen.getByRole("menuitemradio", "opus").tap();
  await expect
    .poll(() => disk.read("projects/p/agents/triage.md"))
    .toBe("---\nterminalAgent: claude\nmodel: opus\n---\n\nSort the tickets.\n");

  await panel.getByRole("button", "Run").tap();
  await expect
    .poll(() =>
      disk
        .exists("projects/p/ran.txt")
        .then((there) => there && disk.read("projects/p/ran.txt")),
    )
    .toBe("Sort the tickets. on opus");

  await panel.getByRole("button", "Terminal Agent").tap();
  await screen.getByRole("menuitemradio", "Codex").tap();
  await expect
    .poll(() => disk.read("projects/p/agents/triage.md"))
    .toBe("---\nterminalAgent: codex\n---\n\nSort the tickets.\n");
  await expect(panel.getByRole("button", "Model")).toHaveCount(0);
});

test("a project from before the renames has its automations moved to agents and its procedures to automations when brood starts, and both open on the page", async ({
  app,
  screen,
  sandbox,
  disk,
  backend,
}) => {
  const project = join(sandbox.projectsDir, "p");
  await mkdir(join(project, "automations"), { recursive: true });
  await writeFile(
    join(project, "automations", "triage.md"),
    "---\nagent: claude\n---\nSort the tickets.\n",
  );
  await mkdir(join(project, "procedures"), { recursive: true });
  await writeFile(
    join(project, "procedures", "nightly.md"),
    "---\nactive: false\nnodes:\n  start: { trigger: manual }\n  sort: { after: [start], automation: triage }\n---\n",
  );
  await rm(join(project, ".brood", "agents"), { recursive: true, force: true });
  await backend.restart();

  await app.open("/");
  await screen.getByRole("button", "Agents").tap();
  await screen.getByRole("option", "triage").tap();
  await expect(
    screen.getByRole("tabpanel", "triage").getByLabel("Instructions"),
  ).toHaveValue("Sort the tickets.");
  await screen.getByRole("button", "Automations").tap();
  await screen.getByRole("option", "nightly").tap();
  await expect(screen.getByRole("tab", "nightly")).toHaveAttribute(
    "aria-selected",
    "true",
  );
  expect(await disk.exists("projects/p/agents/triage.md")).toBe(true);
  expect(await disk.exists("projects/p/automations/nightly.md")).toBe(true);
  expect(await disk.exists("projects/p/procedures")).toBe(false);
});
