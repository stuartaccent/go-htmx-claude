# UI conventions

Read with the root `CLAUDE.md`, which covers fragments, pages and the htmx helpers.

## Building UI

When asked for something on screen, use the first of these that fits:

1. **What the app already has.** Look through `components/`, `partials/` and the pages and fragments for one that does the job, and reuse or copy it (`/go-htmx-claude:new-fragment` for a fragment). Match its spacing and sizes. When nothing fits and you build a piece other pages will want, put it in `components/`, so the next search finds it.
2. **A daisyUI 5 component** (`btn`, `card`, `table`, `tabs`, `badge` …) with its modifiers. Take class names from the `daisyui` skill, not memory: v5 renamed some of v4's.
3. **Tailwind utilities**, for layout and spacing.

- **Theme colours only** (`primary`, `base-100/200/300`, `base-content`, `error` …), never a palette colour (`blue-500`) or hex: only theme colours follow light and dark.
- **No new CSS in `global.css`** unless neither daisyUI nor a utility can do it.
- **Write class names out in full.** Tailwind only finds classes written in the source, so one built in Go (`"badge-" + status`) silently has no style. Spell out each, or add them to `@source inline(...)` in `css/global.css`.
- **This file wins over the `daisyui` skill.** The skill is generic: markup here is templ, not JSX; daisyUI is already installed and built (`task gen:tailwind`), never from a CDN; and Alpine is limited as below.

## Markup

- All markup is templ, matching the surrounding package, including fragment views (`templ (f *XFragment) view()`). An options endpoint returns `components.Options` (a `<select>`/`<datalist>`'s options).
- Use the Tailwind utility where one exists (`list-disc`), never an arbitrary property (`[list-style-type:disc]`). Blueprint's inspector flagging a real utility as an unknown daisyUI class is a false positive.

## What users see

- **Text reads like a person wrote it.** Short sentences, one idea each, everyday words. No packed clauses or parentheticals, no rules the UI already enforces, and nothing about what happens downstream for other people.

- **Show unavailable actions disabled, with the reason.** Never hide a control because it can't be used right now (nothing to add, a precondition missing): a hidden control reads as missing or broken. Put the reason, and what would make it available, in a tooltip. A disabled `.btn` gets no pointer events, so wrap it: `<span class="tooltip" data-tip={ why }><button aria-label={ why } disabled>`. This is for actions the user can't do right now. A control the user has no permission for is the opposite: it isn't rendered at all (`fragment.Editable`, `fragment.CanOpen`; root `CLAUDE.md`), so a read-only view shows no pencils, disabled or not.

## Alpine

- The app loads `@alpinejs/csp`, whose parser rejects optional chaining (`a?.b`) and other non-trivial syntax. Keep expressions to member access, comparisons and calls like `list.includes(x)`, and shape the server data to fit (flat lists or bools, not nested objects). A parser error only shows in the browser console: build, tests and curl all pass.
- **Follow the app's way of doing a control.** Before building a multi-select, a date input or a picker, find how the app already does one and do it the same way; if it doesn't yet, ask how it should work before building. Write an `Alpine.data` function only for real cross-field logic.
- Name an `Alpine.data` component after what owns it: one fragment's is its registered fragment name with a lowercase first letter (`UserPermissionsEdit` → `userPermissionsEdit`), one shared by several fragments in a domain takes the domain as prefix (`userForm`), and only one used across the app gets a generic name (`autoDismiss`, `navPrefApp`). The app's own stores, directives and components go in `pkg/ui/js/app.js`, never `alpine.js`, which is the template's (shared with every project, so it merges cleanly on an update): stores, magics and directives first, then the components, each group alphabetical.
- **The app's own pieces live apart from the template's files.** Icons the app adds go in `pkg/ui/js/icons.js` (`lucide.js` holds the template's and the common actions'); `TestIconsRegistered` fails on an icon named in markup or `navIcons` that neither imports, since a missing one renders as nothing. Menu sections and links go in `pages/nav.go` (`NavMenu`) and each sidebar page's icon in `pages/nav_icons.go` (`navIcons`), not `page.templ`, which is only the shell. A page's own actions go in its speed dial (`components.Fab`'s children), beside Print.
- `task air` doesn't run esbuild. After editing `pkg/ui/js/*.js`, rebuild the bundle with `task gen:esbuild`, or the browser keeps the stale one and a missing `Alpine.data` fails silently.
