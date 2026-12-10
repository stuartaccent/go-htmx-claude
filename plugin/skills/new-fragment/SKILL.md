---
name: new-fragment
description: >
  Build a new htmx fragment (list, create/edit dialog, multi-op dialog) in
  pkg/ui/fragments/<domain>/ the way this repo does it. Use whenever adding a fragment, or
  turning a one-off handler, route or inline piece of a page into one. Covers which reference
  fragment to copy, wiring it into the registry, and the checklist reviews keep catching.
---

# New fragment

The Fragment pattern section of the root `CLAUDE.md` is the rule; this skill is how to apply it without missing a step. Read that section first if it isn't already in context.

Don't write a fragment from memory. Pick the kind below, find this project's reference for it under **Reference fragments** in `.claude/stack.md`, read it (the `.go` and its `.templ`), and copy its shape. The references are live code, so they stay current; this skill doesn't repeat them. A kind with no reference listed: follow the shape here and the root `CLAUDE.md`, and say it becomes the reference (add it to `stack.md`).

## 1. Pick the kind

| Kind | Shape |
|---|---|
| A list or card on a page that loads itself and reloads on an event | `Component` only. `LoadAttrs` uses `fragment.OnLoad(actions.ReloadX)`. |
| A create or edit dialog with one form | `MutableComponent`. Form errors re-render the dialog; a failed write sets `f.dbErr` and `Render` returns `fragment.WithError(f.view(), f.dbErr)`. Success: `cc.HTMXTrigger(...)` or `cc.HTMXRefresh()`, then `SubmitOK`. |
| A dialog holding several actions (add/update/remove rows, approve …) | One `MutableComponent`, a private `xOp` string enum, `Submit` binds op + identity, runs the cheap ownership check, then `switch op` to one method per op. Failure goes through `f.fail`, and `Render` outputs only the toast. Its list reloads bare via a form-only `Reload` flag. |

If none fits, say so and ask before inventing a new shape.

## 2. Write it

- **Files:** `pkg/ui/fragments/<domain>/<thing>.go` and `<thing>.templ`. Type name drops the domain word (`orders.LinesFragment`); the registered name keeps it (`const LinesFragmentName = "OrdersLines"`).
- **Fields:** exported identity fields with `json` tags (filled by `json.Unmarshal` in `FragmentHandler.Load`, never echo's binder). A multi-op dialog's identity fields carry `form` tags too, since its reposts send them flat. Everything `Load`/`Submit` fills is private; `view()` reads the fields directly. No Props structs, no pre-rendered component stored on the struct.
- **Template:** `templ (f *XFragment) view()`, plus bare reload pieces as more methods (`f.list()`). Row sub-templates stay plain functions with parameters. Per-request `hx-vals` come from a `f.vals(op, extra)` method.
- **LoadAttrs:** `func (f XFragment) LoadAttrs(ctx) templ.Attributes { return fragment.LoadAttrs(ctx, XFragmentName, f, <trigger>) }`, with the trigger stated: `fragment.OnClick`, `fragment.OnLoad(events...)` or `fragment.OnEvent(events...)`. Loaded more than one way: take the trigger as a parameter.
- **New reload event:** add an `HTMXEvent` in `pkg/actions/events.go`; fire several with `actions.Triggers(a, b)`.
- **Interface assertions** at the bottom: `var _ fragment.MutableComponent = (*XFragment)(nil)`.

## 3. Errors

- Fetch a posted id with `utils.Found(cc.Queries.GetX(...))`. Check every posted id against what the dialog offers or the parent it belongs to, **before** any transaction.
- `echo.ErrBadRequest` / `ErrNotFound` / `ErrForbidden` only for malformed or forged requests (missing op, unknown op, ids that don't belong together, a locked record).
- A failed write is never `return SubmitInvalid, err`. Dialog: `f.dbErr = fragment.LogError(ctx, messages.Failed("save the X"), err)`. Multi-op: `return f.fail(ctx, msg, err)`.
- A refusal with its own meaning: match `db.Violates(err, "constraint_name")` or `db.ForeignKeyFrom(err, "table")` by name and say why (not logged). A trigger the app matches must raise with `constraint = '...'`.
- Wording shared across dialogs comes from `pkg/ui/messages`; never show `err.Error()`.

## 4. Wire it

1. `fragment.Register(XFragmentName, fragment.Registration{Factory: func() fragment.Component { return &XFragment{} }})` in the domain's `register.go`.
2. A new domain package: add its `Register()` to `pkg/ui/fragments/register.go`.
3. Put it on the page: `<div { (domain.XFragment{ID: id}).LoadAttrs(ctx)... }></div>`, or on the button that opens the dialog with `hx-target="#dialog"`.

Don't add a `SiteAction` or handler method for anything loaded or submitted from a fragment, and don't post from one fragment to another.

## 5. Check before showing it

- [ ] No import of `pkg/ui/partials`, even transitively (`TestFragmentsDoNotImportPartials`).
- [ ] Registered, and the registered name is unique and domain-prefixed.
- [ ] Trigger stated in `LoadAttrs`.
- [ ] A dialog's in-place reload renders bare, not the dialog partial.
- [ ] Every posted id checked; expected DB refusals handled, not 500s.
- [ ] A new or changed rule is in `support/rules/` (and `import.md` if it stays [App]); use the `go-htmx-claude:db-rule` skill if it's a [DB] rule.
- [ ] `task gen:templ` (or the save hook) ran, `go build ./...`, `go vet ./...` clean. Run `task dev:fmt` last.
- [ ] Don't add or flag permission gates unless asked.
