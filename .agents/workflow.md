# Workflow

## Decisions

Research a structural choice before you make it: a pattern, data model, library, or module layout. See how others solve it and weigh the trade-offs.

## Commits

Write the subject as `{fix|feat|update}({branch}): {what it is}`. Use `feat` for a new capability, `fix` for a correction, and `update` for the rest. Put the reasoning in the body.

## Merging

Merge only when every touched package's checks and tests pass, and the change has been reviewed as [review.md](review.md) says.

## Ask first

- Add or upgrade a dependency.
- Change an interface or format that two parts of the system share.
- Delete or rewrite code you did not just write.
- Deploy, publish, or act as the user outside the repo.

## Never

- Commit or push unless asked.
- Force-push or rewrite shared history.
- Commit secrets or build output.
- Use credentials from unintended sources.
- Edit a file an app owns by hand. Change it through the app.
