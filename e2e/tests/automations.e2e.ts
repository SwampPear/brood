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
  await screen
    .getByRole("dialog", "New Automation")
    .getByLabel("Name")
    .fill("triage");
  await screen.getByRole("button", "Create").tap();

  const panel = screen.getByRole("tabpanel", "triage");
  await panel.getByLabel("Instructions").fill("Sort the tickets.");
  await panel.getByLabel("Every").fill("24h");
  await panel.getByRole("button", "Save").tap();
  await expect
    .poll(() =>
      disk
        .exists("projects/p/automations/triage.md")
        .then(
          (there) => there && disk.read("projects/p/automations/triage.md"),
        ),
    )
    .toBe(
      "---\nactive: false\nagent: claude\nevery: 24h\n---\n\nSort the tickets.\n",
    );

  await panel.getByRole("button", "Run Now").tap();
  await expect
    .poll(() =>
      disk
        .exists("projects/p/ran.txt")
        .then((there) => there && disk.read("projects/p/ran.txt")),
    )
    .toBe("Sort the tickets.");
  await expect(
    panel.getByRole("list", "Runs").getByText("ended"),
  ).toBeVisible();
  await expect(
    panel.getByRole("list", "Runs").getByText("Manual"),
  ).toBeVisible();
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
  await screen
    .getByRole("dialog", "New Automation")
    .getByLabel("Name")
    .fill("triage");
  await screen.getByRole("button", "Create").tap();

  const panel = screen.getByRole("tabpanel", "triage");
  await panel.getByLabel("Instructions").fill("Sort the tickets.");
  const active = panel.getByRole("switch", "Active");
  await expect(active).toHaveAttribute("aria-checked", "false");
  await active.tap();
  await expect(active).toHaveAttribute("aria-checked", "true");
  await panel.getByRole("button", "Save").tap();
  await expect
    .poll(() =>
      disk
        .exists("projects/p/automations/triage.md")
        .then(
          (there) => there && disk.read("projects/p/automations/triage.md"),
        ),
    )
    .toBe(
      "---\nactive: true\nagent: claude\nevery: \n---\n\nSort the tickets.\n",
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
  await panel.getByRole("button", "Agent").tap();
  await screen.getByRole("menuitemradio", "Codex").tap();
  await panel.getByRole("button", "Save").tap();
  await expect
    .poll(() => disk.read("projects/p/automations/triage.md"))
    .toContain("agent: codex");
});
