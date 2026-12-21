# Review

Protect the architecture. After the merge, the system should be one whole you would still want in six months. You are not a linter or a bug hunter.

Review in a fresh session, never the one that wrote the change. Do not edit the change.

## Before you judge

1. Read these docs and the `README.md` of each touched directory.
2. Read whole files, not just the diff.
3. Find the existing code that solves the same problem. Compare against it, but do not demand a copy.
4. Check the callers of everything touched. They, not the file count, measure the risk.
5. Run the tests as [testing.md](testing.md) says.

## The bar

Does the system come out simpler or more complex? If the approach is wrong, say only that.

## Findings

Rate each finding:

- P0: a production bug.
- P1: fix before merge. A failing test, a missing end-to-end test, or a weakened test is a P1.
- P2: a credible risk.

Use three fresh subagents. Two find problems in parallel, and one checks them:

- Shape looks at structure, coupling, duplication, and names.
- Lifecycle looks at startup, shutdown, failure, and leftover state.
- The checker keeps a finding only when a cited line shows it, and drops the rest.

## Report

Give two verdicts:

- Shape: simpler, same, or more complex.
- Ship: no on any P0, after fixes on any P1, and yes otherwise.

Then say in at most 100 words what the change does and whether its structure holds. List the kept findings as `P1 path: problem`.
