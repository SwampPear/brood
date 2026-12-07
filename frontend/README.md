# frontend

brood's web interface, a Next app in TypeScript, styled with Tailwind: a sidebar with a project picker and the file tree of the project and each of its repos, a top bar, and an empty main pane. The projects behind the sidebar are an in-memory dummy for now.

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
src/app/          Next's router
src/components/   UI, by domain; core/ is the design system
src/hooks/        Hooks, one per file, by domain: core/ timers and menu gestures, explorer/ tree drag and drop, workspace/ app state
src/types/        Shapes shared across domains
src/utils/        Pure code with no React: class names, paths, tree operations and move rules, and the dummy projects behind the sidebar
tests/            Vitest tests, mirroring src/
```
