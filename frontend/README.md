# frontend

brood's web interface, a Next app in TypeScript, styled with Tailwind: a sidebar with a project picker and the file tree of each of the project's repos, a top bar with tabs for terminals and documents, a Monaco editor for each open document (notes in a live preview, other files as code), and a settings page at `/settings` for the profile's account and appearance and the open project. Profiles, projects and files come from the backend, at `NEXT_PUBLIC_API_URL` or `http://127.0.0.1:4242`.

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
src/components/   UI, by domain; core/ is the design system: dialog/, form/, icon/, menu/ and surface/ (panels, rows); editor/ holds Monaco and the markdown live preview
src/hooks/        Hooks, one per file, by domain: core/ timers and menu gestures, doc/ a document's text on disk, explorer/ tree drag and drop, workspace/ app state
src/types/        Shapes shared across domains
src/utils/        Pure code with no React: class names, paths, tree operations and move rules, and the opal hues
tests/            Vitest tests, mirroring src/
```
