# Style

## Code

- Build it when you need it.
- Write the obvious solution first. Optimize only when needed.
- Extract a pattern on its second duplication, not before.
- Fail with an explicit error, never silently.
- Delete code freely. Less code, fewer bugs.
- Name things so a stranger understands them: `wait_until_saved=true`, not `wait=true`.
- Name a file or package for what it holds, so its name alone tells a stranger what is inside: `cli/serve.go` holds the serve command. A bare verb or a catch-all such as `run`, `handle`, `data` or `common` says nothing, and a helper with one caller lives beside that caller, not in a package of its own.
- Write no comment at the top of a file. Its name and its package say what it holds.
- Give every function, type and enum a short doc comment that says what it does or holds, without repeating its name: `// Returns the user …`, not `// Named returns the user …`.
- Comment a struct's field to its right, on the same line, in a short lowercase phrase: `Nudges map[string]bool // agents with nudges off, each as false`. A field whose name says it all needs none.
- Break a function's body into steps: a blank line between them, and above each a short lowercase comment that says what the step does, such as `// read file`. A body of one step needs neither.
- Write no other comments unless the code cannot say it: a hidden constraint, a workaround's reason, a spec reference.
- Split a function with more than 25 lines of code into one function a step.
- Give a file one concern and name the file for it: `cli/serve.go` holds the serve command and its helpers. Start a new file for a second concern, and split a file that passes 200 lines. Keep what several files share in the package's main file, and never make a file for one small helper.
- Order a file as it reads: constants and types, then the function the file is named for, then its helpers in the order it calls them.
- Choose the plain form over the compact one: a `switch` on a value, not a map of functions.
- Avoid a parameter that is a function taking a function.
- Follow the closest existing example: its layout, names, errors, and tests. If there is none, say so first.

## Prose

- Lead with the point.
- Use short sentences, common words, and the active voice.
- Use one name for one thing.
- Cut filler words such as `leverage`, `robust`, and `seamless`.
- Keep commands, paths, and quotes exact.
- Write each paragraph on one line. Never hard-wrap.
- Format simply: headings, paragraphs, and flat lists.
