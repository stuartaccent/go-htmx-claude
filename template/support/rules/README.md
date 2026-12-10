# Business rules

One place to see what the system enforces. Each file lists the rules for one area. Each rule says where it's enforced, so you know whether it holds however the data gets written or only through the UI.

Written for developers. Paths are relative to the repo root.

| File | Covers |
|---|---|
| [platform.md](platform.md) | Users and permissions, audit, request size, display, names |
| [settings.md](settings.md) | The app-wide settings row |
| [import.md](import.md) | What an import has to check itself, because only the app enforces it |

## Enforcement tags

- **[DB]**: a constraint, trigger or function in `pkg/storage/db/migrations`. Holds for every write, including imports and hand-run SQL.
- **[App]**: checked in Go, usually in a fragment's `Submit` (`pkg/ui/fragments/...`). Holds for writes through the app, but not for imports or SQL.
- **[UI]**: only hidden or pre-filled in the page. Not a rule, just guidance.
- **[Not enforced]**: stored or shown, but nothing acts on it yet. These are gaps to decide on.
- **[Seed]**: comes from reference data in `pkg/storage/db/seed/001_reference.sql`, not code. It can differ per environment.

## Known gaps

The **[Not enforced]** items, collected so they aren't lost in the individual files:

- None yet.

## Keeping this current

When you add or change a rule, update the matching file in the same commit. If a rule is only described in a code comment, it belongs here too.

## Trying to break new and changed rules

A rule isn't done until someone has tried to break it. Rules that look right and pass their tests often only fail when bad data is forced in: a value the form never sends, a change made somewhere else that the rule didn't watch, or a check that only runs on insert.

So for every rule you add or change, before committing:

- **Write the break, not just the rule.** A **[DB]** rule gets a test in `pkg/storage/db/rules/` that tries to break it and expects a refusal. Check that the test fails without your change; a test that passes either way proves nothing.
- **Attack it from the side.** Ask what else can change the data the rule depends on: an update rather than an insert, the other end of a link (the parent, the child), a lookup row edited later, a range edited under its members, a cascade, a value set directly in SQL.
- **Check the UI with the bad data.** Put the forced value in a clone database and open the pages that show it. Does it render, can it still be edited or deleted, and does a refused save say why rather than "Couldn't save"?
- **Never against the dev database.** Use a throwaway clone (migrate, seed, then attack), so nothing has to be cleaned up.
- **App-only means the import must check it.** If a rule stays **[App]**, add it to [import.md](import.md). Prefer making it **[DB]** when that's cheap, so the list stays short.
