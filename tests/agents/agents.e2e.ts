import { writeFile } from "node:fs/promises";
import { join } from "node:path";
import { expect } from "e2e";
import { test } from "../fixtures/brood.ts";
import {
  callTool,
  type Fixtures,
  rightClick,
  row,
  seedProfiles,
  seedProject,
  waitForFile,
} from "../fixtures/helpers.ts";

const TIDY = "---\nterminalAgent: claude\n---\n\nTidy the notes.\n";

// Claude's line stands in for an agent: it writes down its task and where its tools are, then waits as an agent does.
const standIn = `printf '%s' "$BROOD_TASK" > task.txt; printf '%s' "$BROOD_MCP_URL" > url.txt; sleep 60`;

async function openAgent(
  {
    app,
    screen,
    daemon,
    sandbox,
  }: Pick<Fixtures, "app" | "screen" | "daemon" | "sandbox">,
  line = standIn,
) {
  await seedProfiles({ daemon, sandbox }, [
    {
      name: "Personal",
      color: "#818cf8",
      terminalAgentCommands: { claude: line },
    },
  ]);
  const folder = await seedProject({ daemon, sandbox }, "handbook", {
    "agents/tidy.md": TIDY,
    "agents/broken.md": "Tidy.\n",
    "plan.md": "# Plan\n",
  });
  await app.open("/");
  await row(screen, "tidy").click();
  return folder;
}

test("an agent is run from its file, which keeps no history of its runs", async ({
  app,
  screen,
  daemon,
  sandbox,
  disk,
}) => {
  await openAgent({ app, screen, daemon, sandbox });
  const bar = screen.getByRole("region", "Agent tidy");
  await bar.getByRole("button", "Run").click();
  await expect(bar.getByRole("button", "Stop")).toBeVisible();
  expect(await waitForFile(disk, "projects/handbook/task.txt")).toBe(
    "Tidy the notes.",
  );

  const url = await waitForFile(disk, "projects/handbook/url.txt");
  expect(
    (await callTool(url, "hand_off", { note: "Tidied three notes." })).said,
  ).toContain("Handed off");
  await expect(bar.getByRole("button", "Run")).toBeEnabled();
  await expect(bar.getByText("Tidied three notes.")).toHaveCount(0);
  await expect(bar.getByText(/^ended, started/)).toHaveCount(0);
});

test("closing a run's terminal leaves it running, and Stop ends it", async ({
  app,
  screen,
  daemon,
  sandbox,
}) => {
  await openAgent({ app, screen, daemon, sandbox });
  const bar = screen.getByRole("region", "Agent tidy");
  await bar.getByRole("button", "Run").click();
  await bar.getByRole("button", "Open terminal").click();
  await screen.getByRole("button", "Close tidy").last().click();
  await expect(bar.getByRole("button", "Stop")).toBeVisible();
  await bar.getByRole("button", "Stop").click();
  await expect(bar.getByRole("button", "Run")).toBeEnabled();
});

test("a file that cannot run says why until it is mended", async ({
  app,
  screen,
  daemon,
  sandbox,
}) => {
  const folder = await openAgent({ app, screen, daemon, sandbox });
  await row(screen, "broken").click();
  const bar = screen.getByRole("region", "Agent broken");
  await expect(bar.getByRole("alert")).toContainText("It has no frontmatter");
  await expect(bar.getByRole("button", "Run")).toBeDisabled();
  await writeFile(join(folder, "agents/broken.md"), TIDY);
  await expect(bar.getByRole("button", "Run")).toBeEnabled();
});

test("an agent that exits with an error ends its run, and its file is left as it was", async ({
  app,
  screen,
  daemon,
  sandbox,
}) => {
  await openAgent({ app, screen, daemon, sandbox }, 'sh -c "exit 3"');
  const bar = screen.getByRole("region", "Agent tidy");
  await bar.getByRole("button", "Run").click();
  await expect(bar.getByRole("button", "Run")).toBeEnabled();
  await expect(bar.getByRole("alert")).toHaveCount(0);
});

test("the agents are listed apart from the files, and one opens in a tab of its own", async ({
  app,
  screen,
  daemon,
  sandbox,
}) => {
  await openAgent({ app, screen, daemon, sandbox });
  await expect(
    screen.getByRole("tree", "Agents").getByRole("treeitem", "tidy"),
  ).toHaveAttribute("aria-selected", "true");
  await expect(
    screen.getByRole("tree", "Files").getByRole("treeitem", "plan"),
  ).toBeVisible();
  await expect(
    screen.getByRole("tree", "Files").getByRole("treeitem", "agents"),
  ).toHaveCount(0);
  await row(screen, "tidy").click();
  await expect(screen.getByRole("tab", "tidy")).toHaveCount(1);
});

test("a new agent is a file at once, named past the ones there, and what is typed is saved to it and run", async ({
  app,
  screen,
  browser,
  daemon,
  sandbox,
  disk,
}) => {
  await openAgent({ app, screen, daemon, sandbox });
  await screen.getByRole("button", "New Agent").click();
  const page = screen.getByRole("region", "Agent Untitled");
  await expect(page.getByRole("button", "Run")).toBeDisabled();
  await expect(page.getByRole("alert")).toHaveCount(0);
  await page.getByLabel("Instructions").fill("Sort the tickets.");
  await expect
    .poll(() => disk.read("projects/handbook/agents/Untitled.md"))
    .toBe("---\nterminalAgent: claude\n---\n\nSort the tickets.\n");

  await page.getByLabel("Instructions").fill("Close the stale ones.");
  await page.getByRole("button", "Run").click();
  expect(await waitForFile(disk, "projects/handbook/task.txt")).toBe(
    "Close the stale ones.",
  );

  await rightClick(browser, "tree", "Agents");
  await screen.getByRole("menuitem", "New Agent").click();
  await expect(screen.getByRole("tab", "Untitled 2")).toHaveAttribute(
    "aria-selected",
    "true",
  );
});

test("an agent's title renames its file and its tab, with what was just typed, and not onto a name taken", async ({
  app,
  screen,
  daemon,
  sandbox,
  disk,
}) => {
  await openAgent({ app, screen, daemon, sandbox });
  const page = screen.getByRole("region", "Agent tidy");
  const title = page.getByRole("textbox", "Agent name");
  await title.fill("broken");
  await title.press("Enter");
  await expect(page.getByRole("alert")).toContainText(
    "agents/broken.md is taken.",
  );
  await expect(title).toHaveValue("broken");

  await page.getByLabel("Instructions").fill("Tidy everything.");
  await title.fill("sweep");
  await title.press("Enter");
  await expect(screen.getByRole("tab", "sweep")).toHaveAttribute(
    "aria-selected",
    "true",
  );
  await expect(
    screen.getByRole("region", "Agent sweep").getByLabel("Instructions"),
  ).toHaveValue("Tidy everything.");
  expect(await disk.read("projects/handbook/agents/sweep.md")).toContain(
    "Tidy everything.",
  );
  expect(await disk.exists("projects/handbook/agents/tidy.md")).toBe(false);
});

test("an agent in a folder is titled by its own name, and a rename keeps it in its folder", async ({
  app,
  screen,
  daemon,
  sandbox,
  disk,
}) => {
  await seedProject({ daemon, sandbox }, "handbook", {
    "agents/ops/sweep.md": TIDY,
  });
  await app.open("/");
  const agents = screen.getByRole("tree", "Agents");
  await agents.getByRole("treeitem", "ops").click();
  await agents.getByRole("treeitem", "sweep").click();
  const title = screen
    .getByRole("region", "Agent ops/sweep")
    .getByRole("textbox", "Agent name");
  await expect(title).toHaveValue("sweep");
  await title.fill("tidy");
  await title.press("Enter");
  await expect(
    screen
      .getByRole("region", "Agent ops/tidy")
      .getByRole("textbox", "Agent name"),
  ).toHaveValue("tidy");
  expect(await disk.exists("projects/handbook/agents/ops/tidy.md")).toBe(true);
  expect(await disk.exists("projects/handbook/agents/ops/sweep.md")).toBe(
    false,
  );
});

test("the terminal agent and the model are chosen under the instructions, and the model goes with its terminal agent", async ({
  app,
  screen,
  daemon,
  sandbox,
  disk,
}) => {
  await openAgent({ app, screen, daemon, sandbox });
  const page = screen.getByRole("region", "Agent tidy");
  const file = () => disk.read("projects/handbook/agents/tidy.md");
  await page.getByRole("button", "Model").click();
  await screen.getByRole("menuitemradio", "opus").click();
  await expect
    .poll(file)
    .toBe("---\nterminalAgent: claude\nmodel: opus\n---\n\nTidy the notes.\n");
  await page.getByRole("button", "Terminal Agent").click();
  await screen.getByRole("menuitemradio", "Codex").click();
  await expect
    .poll(file)
    .toBe("---\nterminalAgent: codex\n---\n\nTidy the notes.\n");
  await expect(page.getByRole("button", "Model")).toHaveCount(0);
});

test("an agent shown as text is its whole file, and a change made elsewhere appears on its page", async ({
  app,
  screen,
  daemon,
  sandbox,
}) => {
  const folder = await openAgent({ app, screen, daemon, sandbox });
  const page = screen.getByRole("region", "Agent tidy");
  await page.getByRole("button", "Show as text").click();
  await expect(page.getByLabel("File")).toHaveValue(TIDY);
  await page.getByRole("button", "Show as text").click();
  await writeFile(
    join(folder, "agents/tidy.md"),
    TIDY.replace("Tidy the notes.", "Tidy the desk."),
  );
  await expect(page.getByLabel("Instructions")).toHaveValue("Tidy the desk.");
});

test("deleting an agent takes its name typed, and takes its file and its tab", async ({
  app,
  screen,
  daemon,
  sandbox,
  disk,
}) => {
  await openAgent({ app, screen, daemon, sandbox });
  await screen
    .getByRole("region", "Agent tidy")
    .getByRole("button", "Delete Agent")
    .click();
  const confirm = screen.getByRole("dialog", "Delete tidy?");
  await expect(confirm.getByRole("button", "Delete Agent")).toBeDisabled();
  await confirm.getByLabel("Type tidy to confirm").fill("tidy");
  await confirm.getByRole("button", "Delete Agent").click();
  await expect(screen.getByRole("tab", "tidy")).toHaveCount(0);
  expect(await disk.exists("projects/handbook/agents/tidy.md")).toBe(false);
  await expect(row(screen, "tidy")).toHaveCount(0);
});

test("an agent is deleted from its right click, its name typed, and its tab goes with it", async ({
  app,
  screen,
  browser,
  daemon,
  sandbox,
  disk,
}) => {
  await openAgent({ app, screen, daemon, sandbox });
  await rightClick(browser, "treeitem", "tidy");
  await screen.getByRole("menuitem", "Delete Agent").click();
  const confirm = screen.getByRole("dialog", "Delete tidy?");
  await confirm.getByLabel("Type tidy to confirm").fill("tidy");
  await confirm.getByRole("button", "Delete Agent").click();
  await expect(screen.getByRole("tab", "tidy")).toHaveCount(0);
  expect(await disk.exists("projects/handbook/agents/tidy.md")).toBe(false);
  await expect(row(screen, "tidy")).toHaveCount(0);
});

test("a right click on the agents heading offers no delete", async ({
  app,
  screen,
  browser,
  daemon,
  sandbox,
}) => {
  await openAgent({ app, screen, daemon, sandbox });
  await rightClick(browser, "tree", "Agents");
  await expect(screen.getByRole("menuitem", "New Agent")).toBeVisible();
  await expect(screen.getByRole("menuitem", "Delete Agent")).toHaveCount(0);
});

test("a folder is made among the agents, and a new agent made in it is named for its path there", async ({
  app,
  screen,
  browser,
  daemon,
  sandbox,
  disk,
}) => {
  await openAgent({ app, screen, daemon, sandbox });
  await rightClick(browser, "tree", "Agents");
  await screen.getByRole("menuitem", "New Folder").click();
  const dialog = screen.getByRole("dialog", "New Folder");
  await dialog.getByRole("textbox", "Name").fill("ops");
  await dialog.getByRole("button", "Create Folder").click();
  await expect(dialog).toBeHidden();
  await expect(
    screen.getByRole("tree", "Agents").getByRole("treeitem", "ops"),
  ).toBeVisible();
  await expect(
    screen.getByRole("tree", "Files").getByRole("treeitem", "ops"),
  ).toHaveCount(0);

  await rightClick(browser, "treeitem", "ops");
  await screen.getByRole("menuitem", "New Agent").click();
  await expect(screen.getByRole("region", "Agent ops/Untitled")).toBeVisible();
  await expect(row(screen, "ops")).toHaveAttribute("aria-expanded", "true");
  expect(await disk.read("projects/handbook/agents/ops/Untitled.md")).toBe(
    "---\nterminalAgent: claude\n---\n",
  );
});
