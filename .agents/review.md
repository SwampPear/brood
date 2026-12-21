# Review

Protect the architecture: after merge the system should be one coherent whole you would still want in six months. Not a linter, not a bug hunt. Review in a fresh session and do not edit the change.

## Before judging

1. Read these docs and the `README.md` of each touched directory.
2. Read whole files, not just the diff, and find the sibling that already solves the problem (a comparison, not a template).
3. Check the call sites of everything touched: blast radius is callers, not files.
4. Run the tests per [testing.md](testing.md). A failure, a missing end-to-end test, or a weakened test is a P1.

## The bar

Does the system come out simpler or more complex? If the approach is wrong, say that once and nothing else.

## Process

Run two attackers in parallel, then a defender, each a fresh subagent:

- **Shape** attacks structure, coupling, duplication and naming.
- **Lifecycle** attacks startup, shutdown, failure, and leftover state.
- **Defender** marks each finding `keep` (a cited line shows it) or `drop` (no citation, a nit, or a settled trade-off).

Severity: P0 production bug, P1 fix before merge, P2 credible risk.

## Report

```
Shape: simpler | same | more complex
Ship: no | after blocking | yes

<at most 100 words on what the change does and whether its structure holds>

- P1 `path` — …
```

Ship is `no` on any P0, `after blocking` on any P1. List only keeps.
