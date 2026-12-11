import { execFileSync } from "node:child_process";
import { readFile, utimes, writeFile } from "node:fs/promises";
import { join } from "node:path";
import { expect } from "e2e";
import { test } from "../../fixtures/brood.ts";

type Fixtures = Parameters<Parameters<typeof test>[1]>[0];
type Screen = Fixtures["screen"];

const row = (screen: Screen, name: string) =>
  screen.getByRole("treeitem", name);

const git = (dir: string, ...args: string[]) =>
  execFileSync(
    "git",
    ["-c", "user.name=Shell", "-c", "user.email=shell@example.com", ...args],
    {
      cwd: dir,
      encoding: "utf8",
      stdio: ["ignore", "pipe", "pipe"],
    },
  ).trim();

// A worktree a month untouched: its last commit made then, and git's own files in it last written then.
async function monthOld(dir: string) {
  const monthAgo = new Date(Date.now() - 30 * 24 * 60 * 60 * 1000);
  execFileSync(
    "git",
    [
      "-c",
      "user.name=Shell",
      "-c",
      "user.email=shell@example.com",
      "commit",
      "--allow-empty",
      "-m",
      "a month ago",
    ],
    {
      cwd: dir,
      env: { ...process.env, GIT_COMMITTER_DATE: monthAgo.toISOString() },
      stdio: "ignore",
    },
  );
  const gitDir = git(dir, "rev-parse", "--absolute-git-dir");
  for (const name of ["index", "HEAD"])
    await utimes(join(gitDir, name), monthAgo, monthAgo);
}

let worktree = "";

// A worktree of api on feature, ignoring .env, with a .env in it.
test.beforeEach(async ({ api, sandbox }) => {
  await api.createProfile("tester");
  await api.createProject("p");
  await api.request("POST", "/api/repos", { name: "api", git: "local" });
  await api.request("POST", "/api/branches", {
    root: "repo:api",
    name: "feature",
  });
  worktree = join(
    sandbox.projectsDir,
    "p",
    ".brood",
    "worktrees",
    "api",
    "feature",
  );
  await writeFile(join(worktree, ".gitignore"), ".env\n");
  git(worktree, "add", ".gitignore");
  git(worktree, "commit", "-m", "ignore .env");
  await writeFile(join(worktree, ".env"), "TOKEN=kept\n", { mode: 0o600 });
});

async function branchMenu(screen: Screen) {
  await screen.getByRole("button", "Branch main").click();
}

test("a worktree put to sleep leaves the disk and the sidebar, keeps its .env, and opening it wakes it with the .env back", async ({
  app,
  screen,
  disk,
}) => {
  await app.open("/");
  await row(screen, "api").click();
  await expect(row(screen, "feature")).toBeVisible();

  await branchMenu(screen);
  await screen.getByRole("menuitem", "feature · active today").click();

  await expect(row(screen, "feature")).toBeHidden();
  await expect(
    screen.getByText(/Put 1 worktree of api to sleep \(feature\)/),
  ).toBeVisible();
  expect(await disk.exists("projects/p/.brood/worktrees/api/feature")).toBe(
    false,
  );
  expect(
    await disk.exists("projects/p/.brood/asleep/api/feature/files/.env"),
  ).toBe(true);
  expect(
    git(
      join(worktree, "..", "..", "..", "..", ".repos", "api"),
      "branch",
      "--list",
      "feature",
    ),
  ).toContain("feature");

  await branchMenu(screen);
  await screen.getByRole("menuitem", "feature · asleep 0d").click();

  await expect(row(screen, "feature")).toBeVisible();
  expect(await readFile(join(worktree, ".env"), "utf8")).toBe("TOKEN=kept\n");
  expect(await disk.exists("projects/p/.brood/asleep/api/feature")).toBe(false);
});

test("a worktree with changes not in a commit cannot be put to sleep, and the menu says why", async ({
  app,
  screen,
  disk,
}) => {
  await writeFile(join(worktree, "draft.md"), "not committed\n");
  await app.open("/");
  await branchMenu(screen);

  await expect(
    screen.getByRole("menuitem", "feature · has changes not in a commit"),
  ).toBeDisabled();
  expect(
    await disk.exists("projects/p/.brood/worktrees/api/feature/draft.md"),
  ).toBe(true);
});

test("the days before a worktree sleeps are saved on the profile, and 0 turns sleeping off", async ({
  app,
  screen,
  disk,
}) => {
  await app.open("/settings?section=worktrees");
  const days = screen.getByRole("spinbutton", "Days before a worktree sleeps");
  await expect(days).toHaveValue("14");

  await days.fill("0");
  await screen.getByRole("button", "Save").click();

  await expect(screen.getByRole("button", "Save")).toBeDisabled();
  const { profiles } = await disk.readJson<{
    profiles: { name: string; sleepAfterDays: number }[];
  }>("userData/config.json");
  expect(
    profiles.find((profile) => profile.name === "tester")?.sleepAfterDays,
  ).toBe(0);
});

test("the days before a worktree sleeps step up and down by one, and stop at 0", async ({
  app,
  screen,
  disk,
}) => {
  await app.open("/settings?section=worktrees");
  const days = screen.getByRole("spinbutton", "Days before a worktree sleeps");
  await expect(days).toHaveValue("14");

  await screen
    .getByRole("button", "Increase Days before a worktree sleeps")
    .click();
  await expect(days).toHaveValue("15");
  await days.fill("1");
  await screen
    .getByRole("button", "Decrease Days before a worktree sleeps")
    .click();
  await expect(days).toHaveValue("0");
  await expect(
    screen.getByRole("button", "Decrease Days before a worktree sleeps"),
  ).toBeDisabled();

  await screen.getByRole("button", "Save").click();
  await expect(screen.getByRole("button", "Save")).toBeDisabled();
  const { profiles } = await disk.readJson<{
    profiles: { name: string; sleepAfterDays: number }[];
  }>("userData/config.json");
  expect(
    profiles.find((profile) => profile.name === "tester")?.sleepAfterDays,
  ).toBe(0);
});

test("Sleep Dormant Worktrees puts to sleep a worktree a month untouched", async ({
  app,
  screen,
  disk,
}) => {
  await monthOld(worktree);
  await app.open("/");
  await row(screen, "api").click();
  await branchMenu(screen);
  await screen.getByRole("menuitem", "Sleep Dormant Worktrees (1)").click();

  await expect(row(screen, "feature")).toBeHidden();
  await expect(
    screen.getByText(/Put 1 worktree of api to sleep \(feature\)/),
  ).toBeVisible();
  expect(await disk.exists("projects/p/.brood/worktrees/api/feature")).toBe(
    false,
  );
});

test("a worktree a month untouched is put to sleep when brood starts, and the page says so", async ({
  app,
  screen,
  disk,
  backend,
}) => {
  await monthOld(worktree);
  await backend.restart();
  await app.open("/");
  await row(screen, "api").click();

  await expect(
    screen.getByText(/Put 1 worktree of api to sleep \(feature\)/),
  ).toBeVisible();
  await expect(row(screen, "feature")).toBeHidden();
  expect(
    await disk.exists("projects/p/.brood/asleep/api/feature/files/.env"),
  ).toBe(true);
});

test("what was set aside for a branch deleted while asleep is thrown away only by Discard", async ({
  app,
  screen,
  api,
  disk,
  sandbox,
}) => {
  await api.request("POST", "/api/branches/sleep", {
    root: "repo:api",
    name: "feature",
  });
  git(
    join(sandbox.projectsDir, "p", ".repos", "api"),
    "branch",
    "-D",
    "feature",
  );
  await app.open("/");
  await branchMenu(screen);
  await screen.getByRole("menuitem", "feature · branch gone").click();

  const confirm = screen.getByRole(
    "dialog",
    "Discard what was set aside for feature?",
  );
  await expect(confirm.getByText(/\.env will be deleted/)).toBeVisible();
  await confirm.getByRole("button", "Discard").click();

  await expect(confirm).toBeHidden();
  expect(await disk.exists("projects/p/.brood/asleep/api/feature")).toBe(false);
});
