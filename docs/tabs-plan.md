# Plan: the tab bar and tabs

**Status: built.** What differs from the plan below: the tabs have a `TabsProvider` and `useTabs` context, since the strip, the panes and the tree all read them, and `Tree` takes no props: it calls `useTabs` itself, as the explorer's components call their own hooks. `useTree` returns `project` again for the pruning check. The e2e locator has no right or middle click, so `tests/fixtures/helpers.ts` gains `rightClick` and `middleClick` (events sent to the element) and `dragTab`. 20 e2e tests in `tests/tabs/tabs.e2e.ts` and 15 vitest tests in `frontend/tests/utils/tabs.test.ts`.

Port the top bar's tab strip and the tab panes beneath it from `old/` into the refactor: open, pick, close (with its menu), reorder by drag, persist per project. The only tab kind is `doc`, opened from the file tree. Terminals, agents, automations, the inbox, extensions, the checkout (root) filter, the branch menu and the new-tab menu's contents are later ports; the kind table below is the seam they plug into.

## Principles

- **Same as the file-tree plan.** Carry the behavior, not the shape; subtract first; one seam; no placeholder survives; the refactor's folder conventions; one line per paragraph.
- **The strip knows no kind.** It reads a label and an icon from one `TAB_KINDS` table; the panes read a `Pane` from it. A later kind is one entry, not an edit to the strip.
- **Tabs are data, the reducers are pure.** Every change is a function `(OpenTabs, …) → OpenTabs` in `utils/tabs/Tabs.ts`, vitest-tested. The hook only wires them to state and storage.
- **The daemon is the truth about files, the page is the truth about tabs.** Tabs live in the page (localStorage, as before); a tab whose file the tree no longer has is closed by comparing, not by being told.

## What the explorer already gives the tabs

The tabs are built on these, not beside them; none of them changes shape.

- **A project's id is its folder.** `useProjects` returns `open` (the folder) and `openProject(folder)`; `ProjectSwitcher` calls `onOpened` after a switch, create or folder pick. Tabs are keyed by that folder, and the switcher is the only thing that changes the key.
- **A row is `{ root, path }`, with the key `<root>:<path>`** (`utils/explorer/Rows.ts`). A tab's identity is the same pair, so `withTabOpened` dedupes on it and the tree can mark a row selected by comparing keys. `PROJECT_ROOT` and `repo:<name>` come from `types/Tree.ts`.
- **`useTree` answers `{ project, roots }`, and `project` is the folder the roots were read from.** After a switch, `useTree` still holds the old project's roots until its reload lands. Pruning runs only when `tree.project === projects.open`, or the new project's tabs would be closed against the old project's files.
- **Events reach one place.** `page.tsx` calls `useEvents` once and reloads the tree on any event (and the projects on `resync`). Tabs add no subscription: pruning is a function of the tree, so it runs when the tree changes, and every kind of change (delete, rename, move, a dropped event) is covered by the same comparison.
- **The tree owns `selected` today.** `Tree` holds it in local state, set on a file click, and reset by nothing when the project changes. It moves up: the selected row is the active tab's `{ root, path }`, passed in as a prop. Clicking a file opens it and so selects it, and a project switch clears it with the tabs. A folder click still toggles only. Folder open state (`toggled`) stays local to `Tree`.
- **Failures show as `Failure`** (`components/form/Failure.tsx`, `messageOf` in `utils/core/Errors.ts`). The strip has no request that can fail, so it adds none.

## What is ported, replaced, dropped

| Old | Decision | Why |
|---|---|---|
| `types/Tab.ts` | **Port** `Tab` as `{ kind: 'doc'; id; root; path }`, `OpenTabs`, `TabSide`; the other kinds, `PaneLayout`, `SplitDirection`, `NamedTabKind` are **Later** | One kind now, but `Tab` stays a union keyed by `kind`. |
| `OpenTabs.tabsByScope`, `activeByScope` | **Port**, keyed by the project's folder (the daemon's id) | `scope` was a path-like string with nested scopes; the daemon has one level. |
| `OpenTabs.rootByScope`, `activeByRoot`, `tabsShownIn`, `rootOnShow`, `withRootSelected`, `selectedRootOf` | **Later** | The strip filters by the checkout on show; that belongs with the branch menu. Every tab of the project shows for now. |
| `utils/tabs/Tabs.ts` | **Port** `withTabOpened`, `withDocOpened`, `withTabPicked`, `withTabMoved`, `withTabsClosed`, `parseStoredTabs`; drop the rest | Terminal, named, inbox, extension, scope-rename and root helpers have no owner yet. |
| `useTabsState.ts` | **Replace** with `useTabs` returning `{ tabs, activeId, open, pick, move, close }`, plus `prune(tree)` | The effects for `scopeChange`/`docChange` existed because the old backend described renames and removals. The daemon sends `tree{root}` only. |
| `docChange` `moved` / `repo-renamed` retargeting | **Drop** | A moved or renamed file closes its tab. Retargeting needs the daemon to report moves; add it with the rename port. |
| `TabsProvider.tsx` (context) | **Drop** | Only `page.tsx` and the strip use tabs; pass the hook's value down. Add a context when a third consumer exists. |
| `usePersistedState` | **Port** into `hooks/core/usePersistedState.ts`, with the old `utils/core/Stored` parse helper | Same use: `localStorage`, a parser that returns a default for junk. |
| `TabStrip.tsx` | **Port** the strip, tab, close button, middle-click close and Enter to pick; the context menu (Close, Close to the Right, Close Others, Close All) | The new-tab `Menu` and `BranchMenu`, status dots and terminal states are **Later**. |
| `TabPanes.tsx` | **Port** with the rule that a pane mounts the first time it is shown and stays mounted, hidden when not active | Keeps an editor's state and, later, a terminal's shell across picks. Sorted by id so a drag never moves a pane in the page. |
| `TabKinds.tsx` | **Port** as `components/tabs/TabKinds.tsx` with the `doc` entry only | `closed` hook dropped until a kind needs it. |
| `useTabDrag.ts` | **Port** unchanged in behavior, in the last commit | Self-contained, so it lands after the rest works. |
| `ContextMenu` | **Port** into `components/core/ContextMenu.tsx` on Radix, beside `Menu` | The refactor has only the dropdown, `components/core/Menu.tsx`; copy its `SURFACE` and `ITEM` styles and the `MenuSection` shape from `types/Menu.ts`, so one menu look serves both. |
| `e2e/tests/tabs/tabs.e2e.ts` (26 tests) | **Port** the ones for what is ported; **Later** for terminals, shells, scopes, settings page | Listed below. |

## Frontend

1. **`types/Tab.ts`**: `Tab`, `OpenTabs { tabsByProject, activeByProject }`, `TabSide`.
2. **`utils/tabs/Tabs.ts`**: the reducers above. `withTabOpened` appends and activates, or activates the existing tab for the same `root` and `path`. `withTabsClosed` activates the tab after the closed active one, else the one before, else none (the old rule, tested in `tests/utils/tabs/Tabs.test.ts`). `withTabsPruned(open, project, roots)` closes doc tabs whose `root` and `path` are not in the given trees. `parseStoredTabs` returns `NO_TABS` for anything malformed.
3. **`hooks/core/usePersistedState.ts`**, **`hooks/tabs/useTabs.ts`**: state keyed by the open project's folder; `null` project means no tabs. Calls `withTabsPruned` whenever `useTree` hands it new roots, but only when `tree.project === projects.open` and the tree has no `error`, or a project switch or a lost connection would close every tab. It takes `open` and the tree as arguments; it does not call `useProjects` or `useTree` itself, so `page.tsx` stays the one place that reads them.
4. **`components/tabs/TabKinds.tsx`**: `TabKind { label, icon, Pane }`; `doc` takes `displayName` and `iconFor` from `utils/file/Files.ts`.
5. **`components/tabs/TabStrip.tsx`**, **`TabPanes.tsx`**, **`components/core/ContextMenu.tsx`**: ported as above, using `Container`, `ROW_LAYOUT`, `ICON_BUTTON`, Tailwind tokens from `globals.css` (`h-row`, `gap-gutter`, `fg`, `surface-raised`).
6. **`TreeRow` and `Tree`**: `Tree` takes `activeKey` and `onOpen(root, path)` and drops its own `selected` state; a click or Enter on a file calls `onOpen` and the row is selected when its key is the active tab's. `page.tsx` passes `tabs.open` and the active tab's key, puts `<TabStrip>` left of `ProfileMenu` in the top bar, and wraps `main` in `<TabPanes>`. The `main` placeholder text stays as the empty state shown when no tab is active.
7. **The doc pane.** It shows the file's name and path until the editor port lands. Decided: this is enough for this slice, and no file-read route is added. The work here is the tabs themselves.
8. **`hooks/tabs/useTabDrag.ts`** (last commit): ported as it is, the `application/x-brood-tab` drag type kept.

## Tests

- **vitest** (`frontend/tests/utils/tabs/Tabs.test.ts`): open dedupes, close picks the neighbour, close right/others/all, move before and after, prune keeps tabs when their file exists and closes them when it does not, stored junk parses to `NO_TABS`.
- **Explorer e2e** (`tests/explorer/tree.e2e.ts`, `live.e2e.ts`, `tests/project/`, `tests/layout/home.e2e.ts`) are rerun: any that click a file for selection now also open a tab, and the home test's top-bar assertions must allow the strip beside the profile menu.
- **e2e** in `tests/tabs/`, ported by name from the old file and rewritten against a seeded project (no shells): the strip stands in the top bar a gutter from the edge and shares the profile's height and centre line; opening a file shows a tab and picks it; Enter on a tab shows it; closing the tab on show shows the one after it, or before at the end; closing one not on show keeps the one on show; close others, close to the right (left out where there is nothing to close, left out on the last tab), close all shows the empty state; middle-click closes; the strip and the tab on show survive a reload; each project keeps its own tabs; a file deleted or renamed on disk closes its tab, through the tree's live update; switching projects through the project menu swaps the strip and the tree's selection together, and a failed switch leaves both; a tab dragged past another takes its place and keeps it after a reload, and a drop past the last goes to the end.
- Per the repo's habit, run one e2e file while working and `make e2e` once at the end.

## Order of work, one commit each

1. `types/Tab.ts`, `utils/tabs/Tabs.ts`, `usePersistedState`, `useTabs`, with vitest. No UI.
2. `TabKinds`, `TabStrip`, `TabPanes`, the tree's open action, `page.tsx` wiring. e2e: open, pick, Enter, close, close the tab on show, reload.
3. `ContextMenu` and the close menu, middle-click close. e2e: the menu cases.
4. Pruning against the tree, per-project tabs, and the tree's selection following the active tab (done with the `Tree` prop change in step 2, tested here). e2e: delete a file on disk, switch projects.
5. `useTabDrag`. e2e: the three drag cases.

## Later ports this leaves room for

New-tab menu with terminals and agents; the checkout filter and branch menu (`rootByProject`, `activeByRoot`, `tabsShownIn`); retargeting tabs on move and rename once the daemon reports them; status dots; extension tabs; terminal split state in `Tab`.
