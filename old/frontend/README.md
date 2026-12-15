# frontend

brood's web interface, a Next app in TypeScript, styled with Tailwind: a sidebar with a project picker, the project's own notes and the file tree of each of its repos, marked with what git says changed and kept in step with the disk, a top bar with tabs for terminals and documents, a Monaco editor for each open document, every file as plain text the way VS Code shows it except one an extension claims, which opens as that extension's page (a Jupyter notebook opens as its cells, through the extension brood ships with in `extensions/jupyter`), and a settings page at `/settings` for the profile's account and appearance and the open project. Profiles, projects and files come from the backend, at `NEXT_PUBLIC_API_URL` or `http://127.0.0.1:4242`.

## Running it

```sh
npm install
npm run dev        # 3000, or $PORT
npm run build
npm run typecheck
npm test           # vitest
npm run fmt
```

## Layout

```
src/api/          The backend's routes, one function each
src/app/          Next's router
src/components/   UI, by domain; core/ is the design system: dialog/, form/, icon/, menu/ and surface/ (panels, rows); editor/ holds the Monaco editor, extensions/ the frames an extension's page runs in
src/hooks/        Hooks, one per file, by domain: core/ timers and menu gestures, doc/ a document's text on disk, explorer/ tree drag and drop, workspace/ app state
src/types/        Shapes shared across domains
src/utils/        Pure code with no React: class names, paths, tree operations and move rules, the opal hues, and the Shiki highlighter in editor/
tests/            Vitest tests, mirroring src/
```
