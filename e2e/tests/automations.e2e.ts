import { mkdir, writeFile } from "node:fs/promises";
import { join } from "node:path";
import { expect } from "e2e";
import { test } from "../fixtures/brood.ts";

// Claude's line stands in for the agent: it writes the instructions it was handed where the test can read them, and exits.
test.beforeEach(async ({ api }) => {
  await api.createProfile("tester");
  await api.createProject("p");
  await api.request("PUT", "/api/profiles", {
    from: "tester",
    agentCommands: { claude: `printf '%s' "$BROOD_TASK" > ran.txt` },
  });
});

test("an automation made on the page is saved as a file, and running it hands its agent the instructions", async ({
  app,
  screen,
  disk,
}) => {
  await app.open("/");
  await screen.getByRole("button", "Options for Automations").tap();
  await screen.getByRole("menuitem", "New Automation").tap();

  const panel = screen.getByRole("tabpanel", "Untitled");
  await panel.getByLabel("Instructions").fill("Sort the tickets.");
  await panel.getByRole("button", "Add Trigger").tap();
  await screen.getByRole("menuitem", "Schedule").tap();
  await screen.getByRole("menuitem", "Day").tap();
  await expect(panel.getByRole("spinbutton", "Trigger 1")).toHaveValue("1");
  await expect
    .poll(() =>
      disk
        .exists("projects/p/automations/Untitled.md")
        .then(
          (there) => there && disk.read("projects/p/automations/Untitled.md"),
        ),
    )
    .toBe(
      "---\nactive: false\nagent: claude\ntriggers:\n  - every: 24h\n---\n\nSort the tickets.\n",
    );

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

test("New Automation opens an Untitled automation at once, numbered past a name already taken", async ({
  app,
  screen,
  sandbox,
}) => {
  await mkdir(join(sandbox.projectsDir, "p", "automations"), {
    recursive: true,
  });
  await writeFile(
    join(sandbox.projectsDir, "p", "automations", "Untitled.md"),
    "---\nagent: claude\n---\nhi\n",
  );

  await app.open("/");
  await screen.getByRole("button", "Options for Automations").tap();
  await screen.getByRole("menuitem", "New Automation").tap();
  await expect(screen.getByRole("dialog")).toHaveCount(0);
  await expect(screen.getByRole("tab", "Untitled 2")).toHaveAttribute(
    "aria-selected",
    "true",
  );

  await screen.getByRole("button", "Options for Automations").tap();
  await screen.getByRole("menuitem", "New Automation").tap();
  await expect(screen.getByRole("tab", "Untitled 3")).toHaveAttribute(
    "aria-selected",
    "true",
  );
});

test("a draft cannot take a saved automation's name in another case, and so cannot save over it", async ({
  app,
  screen,
  sandbox,
  disk,
}) => {
  await mkdir(join(sandbox.projectsDir, "p", "automations"), {
    recursive: true,
  });
  await writeFile(
    join(sandbox.projectsDir, "p", "automations", "Triage.md"),
    "---\nagent: claude\n---\nhi\n",
  );

  await app.open("/");
  await screen.getByRole("button", "Options for Automations").tap();
  await screen.getByRole("menuitem", "New Automation").tap();
  const panel = screen.getByRole("tabpanel", "Untitled");
  await panel.getByRole("textbox", "Automation name").fill("triage");
  await panel.getByRole("textbox", "Automation name").press("Enter");
  await expect(panel.getByRole("alert")).toHaveText("triage is taken.");
  expect(await disk.read("projects/p/automations/Triage.md")).toBe(
    "---\nagent: claude\n---\nhi\n",
  );
});

test("a change made to an open automation's file elsewhere shows on the page when nothing there is unsaved", async ({
  app,
  screen,
  sandbox,
}) => {
  await mkdir(join(sandbox.projectsDir, "p", "automations"), {
    recursive: true,
  });
  const file = join(sandbox.projectsDir, "p", "automations", "triage.md");
  await writeFile(file, "---\nagent: claude\n---\nSort the tickets.\n");

  await app.open("/");
  await screen.getByRole("button", "Automations").tap();
  await screen.getByRole("option", "triage").tap();
  const panel = screen.getByRole("tabpanel", "triage");
  await expect(panel.getByLabel("Instructions")).toHaveValue(
    "Sort the tickets.",
  );

  await writeFile(file, "---\nagent: claude\n---\nClose the stale ones.\n");
  await expect(panel.getByLabel("Instructions")).toHaveValue(
    "Close the stale ones.",
  );
});

test("an automation's title is a field that renames it: a draft at once, a saved one with its file, and not onto a name taken", async ({
  app,
  screen,
  sandbox,
  disk,
}) => {
  await mkdir(join(sandbox.projectsDir, "p", "automations"), {
    recursive: true,
  });
  await writeFile(
    join(sandbox.projectsDir, "p", "automations", "taken.md"),
    "---\nagent: claude\n---\nhi\n",
  );

  await app.open("/");
  await screen.getByRole("button", "Options for Automations").tap();
  await screen.getByRole("menuitem", "New Automation").tap();

  await expect(screen.getByRole("textbox", "Automation name")).toHaveValue(
    "Untitled",
  );
  await screen.getByRole("textbox", "Automation name").fill("triage");
  await screen.getByRole("textbox", "Automation name").press("Enter");
  const panel = screen.getByRole("tabpanel", "triage");
  await expect(panel.getByRole("textbox", "Automation name")).toHaveValue(
    "triage",
  );
  await panel.getByLabel("Instructions").fill("Sort the tickets.");
  await expect
    .poll(() => disk.exists("projects/p/automations/triage.md"))
    .toBe(true);

  await panel.getByRole("textbox", "Automation name").fill("taken");
  await panel.getByRole("textbox", "Automation name").press("Enter");
  await expect(panel.getByRole("alert")).toHaveText("taken is taken.");
  await panel.getByRole("textbox", "Automation name").fill("sorting");
  await panel.getByRole("textbox", "Automation name").press("Enter");
  await expect
    .poll(() => disk.exists("projects/p/automations/sorting.md"))
    .toBe(true);
  expect(await disk.exists("projects/p/automations/triage.md")).toBe(false);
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
  await mkdir(join(sandbox.projectsDir, "p", "automations"), {
    recursive: true,
  });
  await writeFile(
    join(sandbox.projectsDir, "p", "automations", "broken.md"),
    "---\nagent: nobody\n---\nhi\n",
  );

  await app.open("/");
  await screen.getByRole("button", "Automations").tap();
  await screen.getByRole("option", "broken").tap();
  await expect(
    screen.getByRole("tabpanel", "broken").getByRole("alert"),
  ).toHaveText('Its agent "nobody" is not one brood runs.');
});

test("the automations folder lists each automation, which opens in one tab of its own, and the notes tree leaves the folder out", async ({
  app,
  screen,
  sandbox,
}) => {
  await mkdir(join(sandbox.projectsDir, "p", "automations"), {
    recursive: true,
  });
  await writeFile(
    join(sandbox.projectsDir, "p", "automations", "triage.md"),
    "---\nagent: claude\n---\nSort the tickets.\n",
  );

  await writeFile(join(sandbox.projectsDir, "p", "plan.md"), "# plan\n");

  await app.open("/");
  await expect(screen.getByRole("treeitem", "plan.md")).toBeVisible();
  await expect(screen.getByRole("treeitem", "automations")).toHaveCount(0);
  await screen.getByRole("button", "Automations").tap();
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

test("the Active switch turns an automation on, and saving writes it to its file", async ({
  app,
  screen,
  disk,
}) => {
  await app.open("/");
  await screen.getByRole("button", "Options for Automations").tap();
  await screen.getByRole("menuitem", "New Automation").tap();

  const panel = screen.getByRole("tabpanel", "Untitled");
  await panel.getByLabel("Instructions").fill("Sort the tickets.");
  const active = panel.getByRole("switch", "Active");
  await expect(active).toHaveAttribute("aria-checked", "false");
  await active.tap();
  await expect(active).toHaveAttribute("aria-checked", "true");
  await expect
    .poll(() =>
      disk
        .exists("projects/p/automations/Untitled.md")
        .then(
          (there) => there && disk.read("projects/p/automations/Untitled.md"),
        ),
    )
    .toBe(
      "---\nactive: true\nagent: claude\ntriggers: []\n---\n\nSort the tickets.\n",
    );
});

test("the Agent select at the foot of the instructions picks the agent, and saving writes it to its file", async ({
  app,
  screen,
  sandbox,
  disk,
}) => {
  await mkdir(join(sandbox.projectsDir, "p", "automations"), {
    recursive: true,
  });
  await writeFile(
    join(sandbox.projectsDir, "p", "automations", "triage.md"),
    "---\nagent: claude\n---\nSort the tickets.\n",
  );

  await app.open("/");
  await screen.getByRole("button", "Automations").tap();
  await screen.getByRole("option", "triage").tap();

  const panel = screen.getByRole("tabpanel", "triage");
  await expect(panel.getByLabel("Instructions")).toHaveValue(
    "Sort the tickets.",
  );
  await panel.getByRole("button", "Terminal Agent").tap();
  await screen.getByRole("menuitemradio", "Codex").tap();
  await expect
    .poll(() => disk.read("projects/p/automations/triage.md"))
    .toContain("agent: codex");
});

test("triggers added on the page are written to the file, any one of them starting it, and a file from before triggers shows its every as one", async ({
  app,
  screen,
  sandbox,
  disk,
}) => {
  await mkdir(join(sandbox.projectsDir, "p", "automations"), {
    recursive: true,
  });
  await writeFile(
    join(sandbox.projectsDir, "p", "automations", "triage.md"),
    "---\nagent: claude\nevery: 30m\n---\nSort the tickets.\n",
  );

  await app.open("/");
  await screen.getByRole("button", "Automations").tap();
  await screen.getByRole("option", "triage").tap();

  const panel = screen.getByRole("tabpanel", "triage");
  await expect(panel.getByRole("spinbutton", "Trigger 1")).toHaveValue("30");
  await expect(panel.getByRole("button", "Trigger 1 unit")).toHaveText(
    "Minute",
  );
  await panel.getByRole("button", "Add Trigger").tap();
  await screen.getByRole("menuitem", "Schedule").tap();
  await screen.getByRole("menuitem", "Day").tap();
  await expect(panel.getByRole("spinbutton", "Trigger 2")).toHaveValue("1");
  await expect
    .poll(() => disk.read("projects/p/automations/triage.md"))
    .toBe(
      "---\nactive: false\nagent: claude\ntriggers:\n  - every: 30m\n  - every: 24h\n---\n\nSort the tickets.\n",
    );

  await panel.getByRole("spinbutton", "Trigger 2").fill("0");
  await expect(panel.getByRole("alert")).toContainText(
    'Every "0h" is not a duration of a minute or more',
  );
});

test("a schedule is added by its unit, shown as a number of that unit, and written to the file as that long", async ({
  app,
  screen,
  disk,
}) => {
  await app.open("/");
  await screen.getByRole("button", "Options for Automations").tap();
  await screen.getByRole("menuitem", "New Automation").tap();

  const panel = screen.getByRole("tabpanel", "Untitled");
  await panel.getByLabel("Instructions").fill("Sort the tickets.");
  for (const unit of ["Minute", "Hour", "Day"]) {
    await panel.getByRole("button", "Add Trigger").tap();
    await screen.getByRole("menuitem", "Schedule").tap();
    await screen.getByRole("menuitem", unit).tap();
  }
  await expect(panel.getByRole("list", "Triggers")).toContainText("Schedule");
  await panel.getByRole("spinbutton", "Trigger 1").fill("5");
  await panel.getByRole("button", "Trigger 2 unit").tap();
  await screen.getByRole("menuitemradio", "Day").tap();
  await expect
    .poll(() =>
      disk
        .exists("projects/p/automations/Untitled.md")
        .then(
          (there) => there && disk.read("projects/p/automations/Untitled.md"),
        ),
    )
    .toBe(
      "---\nactive: false\nagent: claude\ntriggers:\n  - every: 5m\n  - every: 24h\n  - every: 24h\n---\n\nSort the tickets.\n",
    );
});

test("a trigger's kind is chosen on the page, and one run by hand is written to the file as manual", async ({
  app,
  screen,
  disk,
}) => {
  await app.open("/");
  await screen.getByRole("button", "Options for Automations").tap();
  await screen.getByRole("menuitem", "New Automation").tap();

  const panel = screen.getByRole("tabpanel", "Untitled");
  await panel.getByLabel("Instructions").fill("Sort the tickets.");
  await panel.getByRole("button", "Add Trigger").tap();
  await screen.getByRole("menuitem", "Manual").tap();
  await expect(panel.getByRole("spinbutton", "Trigger 1")).toHaveCount(0);
  await expect
    .poll(() =>
      disk
        .exists("projects/p/automations/Untitled.md")
        .then(
          (there) => there && disk.read("projects/p/automations/Untitled.md"),
        ),
    )
    .toBe(
      "---\nactive: false\nagent: claude\ntriggers:\n  - manual\n---\n\nSort the tickets.\n",
    );
});

test("the run button stops the run while one is going, and runs it again once it has ended", async ({
  app,
  screen,
  api,
  sandbox,
}) => {
  await api.request("PUT", "/api/profiles", {
    from: "tester",
    agentCommands: { claude: "sleep 60" },
  });
  await mkdir(join(sandbox.projectsDir, "p", "automations"), {
    recursive: true,
  });
  await writeFile(
    join(sandbox.projectsDir, "p", "automations", "triage.md"),
    "---\nagent: claude\n---\nSort the tickets.\n",
  );

  await app.open("/");
  await screen.getByRole("button", "Automations").tap();
  await screen.getByRole("option", "triage").tap();
  const panel = screen.getByRole("tabpanel", "triage");
  await panel.getByRole("button", "Run").tap();
  await expect(panel.getByRole("button", "Run")).toHaveCount(0);
  await panel.getByRole("button", "Stop").tap();
  await expect(panel.getByRole("button", "Stop")).toHaveCount(0);
  await expect(panel.getByRole("button", "Run")).toBeVisible();
  const { runs } = await api.request("GET", "/api/automations");
  expect(runs.map((run: { outcome: string }) => run.outcome)).not.toContain(
    "running",
  );
});

test("the trash button deletes an automation's file once its name is typed to confirm", async ({
  app,
  screen,
  sandbox,
  disk,
}) => {
  await mkdir(join(sandbox.projectsDir, "p", "automations"), {
    recursive: true,
  });
  await writeFile(
    join(sandbox.projectsDir, "p", "automations", "triage.md"),
    "---\nagent: claude\n---\nSort the tickets.\n",
  );

  await app.open("/");
  await screen.getByRole("button", "Automations").tap();
  await screen.getByRole("option", "triage").tap();
  await screen
    .getByRole("tabpanel", "triage")
    .getByRole("button", "Delete Automation")
    .tap();
  const confirm = screen.getByRole("dialog", "Delete triage?");
  await expect(
    confirm.getByRole("button", "Delete Automation"),
  ).toBeDisabled();
  await confirm.getByLabel("Type triage to confirm").fill("triage");
  await confirm.getByRole("button", "Delete Automation").tap();
  await expect
    .poll(() => disk.exists("projects/p/automations/triage.md"))
    .toBe(false);
  await expect(screen.getByRole("tabpanel", "triage")).toHaveCount(0);
});

test("running an automation marks the project's folder as trusted in Claude Code's state, so its agent is not asked", async ({
  app,
  screen,
  sandbox,
  disk,
}) => {
  await writeFile(join(sandbox.root, "claude.json"), '{"numStartups": 3}');
  await mkdir(join(sandbox.projectsDir, "p", "automations"), {
    recursive: true,
  });
  await writeFile(
    join(sandbox.projectsDir, "p", "automations", "triage.md"),
    "---\nagent: claude\n---\nSort the tickets.\n",
  );

  await app.open("/");
  await screen.getByRole("button", "Automations").tap();
  await screen.getByRole("option", "triage").tap();
  await screen.getByRole("tabpanel", "triage").getByRole("button", "Run").tap();
  await expect
    .poll(() => disk.exists("projects/p/ran.txt"))
    .toBe(true);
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

test("a model chosen for an automation is written to its file and handed to its agent, and changing the agent drops it", async ({
  app,
  api,
  screen,
  sandbox,
  disk,
}) => {
  await api.request("PUT", "/api/profiles", {
    from: "tester",
    agentCommands: {
      claude: `printf '%s on %s' "$BROOD_TASK" "$BROOD_MODEL" > ran.txt`,
    },
  });
  await mkdir(join(sandbox.projectsDir, "p", "automations"), {
    recursive: true,
  });
  await writeFile(
    join(sandbox.projectsDir, "p", "automations", "triage.md"),
    "---\nagent: claude\nmodel: one-not-offered\n---\nSort the tickets.\n",
  );

  await app.open("/");
  await screen.getByRole("button", "Automations").tap();
  await screen.getByRole("option", "triage").tap();

  const panel = screen.getByRole("tabpanel", "triage");
  await expect(panel.getByRole("button", "Model")).toHaveText(
    "one-not-offered",
  );
  await panel.getByRole("button", "Model").tap();
  await screen.getByRole("menuitemradio", "opus").tap();
  await expect
    .poll(() => disk.read("projects/p/automations/triage.md"))
    .toBe(
      "---\nactive: false\nagent: claude\nmodel: opus\ntriggers: []\n---\n\nSort the tickets.\n",
    );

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
    .poll(() => disk.read("projects/p/automations/triage.md"))
    .toBe(
      "---\nactive: false\nagent: codex\ntriggers: []\n---\n\nSort the tickets.\n",
    );
  await expect(panel.getByRole("button", "Model")).toHaveCount(0);
});
