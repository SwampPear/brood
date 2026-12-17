# Agents

This file is the agent context for this repository, written for any coding agent. Follow it as-is: there is no harness-specific setup, and per-directory `AGENTS.md` files override it where they disagree.

## First steps

Read the `README.md` of every directory you touch before changing anything, and its `AGENTS.md` where it has one: each directory's `AGENTS.md` carries rules of its own. The packages are `cli/` (Rust), `daemon/` (Rust), `frontend/` (Next.js), `extensions/` (TypeScript pages shown in a tab), `tests/` (end-to-end) and `release/` (the npm packages).

This context is short on purpose. Simplicity and elegance win.

## Standards

1. **YAGNI**: do not build it until you need it.
2. **DRY**: extract a pattern after the second duplication, not before.
3. **Fail fast**: explicit errors beat silent failures.
4. **Simple first**: write the obvious solution and optimize only when needed.
5. **Delete aggressively**: less code means fewer bugs.
6. **Semantic naming**: name variables, parameters, and endpoints verbosely enough that humans and language models understand them without context (e.g. `wait_until_obs_is_saved=true`, not `wait=true`).
7. **No comments**: write zero comments or docblocks unless the code genuinely cannot say it: a non-obvious constraint, a workaround with its reason, or a spec reference.
8. **Read before you write**: find the closest existing example in the repo and follow its layout, naming, error handling, import order, and test style. If there is no precedent, say so before inventing one.
9. **TypeScript**: no semicolons, and prefer interfaces.
10. **Rust**: `cargo fmt` and clippy with warnings denied are the style. Order a file as constants, then private types and functions, then public ones last.

## Tests

Write an end-to-end test in `tests/<feature>/` for any change a user can see or that reaches the disk, following `tests/AGENTS.md`. Add to the file for that subject, or start one for a new subject. Never overwrite or delete a test that is already there to make room for a change: change one of its assertions only when the behaviour it checks changed on purpose, and say so in the commit.

Do not run the whole end-to-end suite by default: it is slow. Run each package's own checks and the end-to-end files for what you changed, with `make -C tests test ARGS="<feature>/<file>.e2e.ts"`. Run the whole suite only for a significant or important change, such as a new feature, a change to code many features share, or a rebase that brings in a lot, and then once, when the change is finished. A follow-up fix, a review fix, or a change to wording or docs does not need it again.

## Commits

Write the subject as `{fix|feat|update}({branch}): {what it is}`, where `{branch}` is the branch you commit on: `feat` is a new capability, `fix` is something wrong made right, `update` is everything else. Put the reasoning in the body. Commits older than this rule do not follow it, and nobody rewrites them.

## Decisions

Research a structural or architectural decision before making it: patterns, data models, libraries, module organisation. Look up how others solve the problem and weigh the trade-offs. This is for non-trivial decisions, not routine changes.

## Merging

Run every touched package's checks before merging or opening a PR, or all of them but the end-to-end suite with `make test` at the root: `make vet` and `make test` in `cli/` and `daemon/`, `npm run typecheck`, `npm test` and `npm run fmt:check` in `frontend/`, `make test` in `extensions/`, and the end-to-end suite in `tests/`, whole or only the files the change touches, as Tests says. All must pass. Review every change against `.agents/review.md` first, in a fresh session and never in the context that wrote the change. Judge blast radius by callers, not by files touched.

## Living context

This context is a living document. When the written rules disagree with the patterns actually in the codebase or in the change at hand, propose an update: add a followed-but-unwritten convention, fix a rule the codebase has outgrown, or log a reusable lesson in `.agents/lessons.md`.

## Boundaries

### Do freely

- Read any file in the repo.
- Run linters, type checks, and tests.
- Make code changes.

### Ask first

- Install or upgrade dependencies.
- Change a public interface, a route, or a format that two parts of the system share.
- Delete or rewrite code you did not just write.
- Do anything that deploys, publishes, or sends outward.
- Write to external systems (CLIs, agent integrations, and the like) on the user's behalf, especially anything said or sent as the user.

### Never

- Commit or push unless asked.
- Review a change in the same session that wrote it; start a fresh session for the review.
- Commit secrets, `.env` files, or credentials.
- Commit build output (`node_modules/`, `.next/`, `target/`, or anything else the build writes).
- Force-push or rewrite shared history.
- Use environment variables from unintended sources (commented-out values, values found elsewhere on the machine).
- Edit a file an app owns (its config or state) by hand; change it through the app's API.

## Voice

Be concise and direct in every message. Lead with the point, use short sentences and common words in the active voice, and use one name for one thing. Cut weightless words such as `delve`, `leverage`, `robust`, `seamless`, and `landscape`. Keep commands, paths, field names, and quotations exact.

Write each paragraph as one long line and never hard-wrap prose: the editor wraps to its own width, and hard breaks land in the file as stray newlines.
