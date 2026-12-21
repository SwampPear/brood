# Workflow

## Decisions

Research structural choices (patterns, data models, libraries, module layout) before making them: see how others solve it and weigh the trade-offs.

## Commits

Subject: `{fix|feat|update}({branch}): {what it is}`. `feat` adds a capability, `fix` corrects something, `update` is the rest. Reasoning goes in the body.

## Merging

Every touched package's checks and tests pass, and the change has been reviewed per [review.md](review.md) in a fresh session.

## Ask first

- Adding or upgrading dependencies.
- Changing an interface or format two parts of the system share.
- Deleting or rewriting code you did not just write.
- Anything that deploys, publishes, or acts as the user outside the repo.

## Never

- Commit or push unless asked; force-push or rewrite shared history.
- Commit secrets or build output.
- Use credentials from unintended sources.
- Hand-edit a file an app owns; go through the app.
