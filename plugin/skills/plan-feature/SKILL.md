---
name: plan-feature
description: >
  Plan a new feature or a sizeable change before any code: establish the facts, ask every open
  question in numbered batches, attack the design, then save it to support/plan/. Use when asked
  to plan something, to start an item from the project's plan backlog, or to rework an existing
  plan. Not for small fixes, or a change whose approach the user has already spelt out.
---

# Plan a feature

`.claude/stack.md` names this project's old system and legacy data (**Imports**), the other systems that read its data (**Other readers**) and any plan backlog (**Planning**). Read it first.

Facts first, then questions, then a design. No code, migrations or dev DB writes until the user says to build: an answered question or a fact from them isn't a go-ahead.

## 1. Facts

- Read the area's `support/rules/<area>.md` and the Known gaps in `support/rules/README.md`, any plan already in `support/plan/`, and the backlog if `stack.md` names one. Don't reopen what they record as decided.
- If the feature replaces an old system, look at how it did it: its code, and its data (read only, from where `stack.md` says). Count rows and find the latest date, as a table nobody used is a different plan. If it isn't available, ask; don't fill it in.
- Find the closest thing already built here and say what can be reused. An old system is the floor: say where it was manual or awkward, and suggest small usability wins for the user to accept or drop.
- Report the facts briefly before designing anything.

Label each point that shapes the design: **evidence** (with the file, query or count), **decided** (by the user or client, with the date) or **guess**. Every guess becomes a question or goes.

## 2. Questions

- Ask in numbered batches of up to six, one decision each, the ones others hang on first. Give a recommendation and why in a line, so "1 yes 2 gap 3 no" answers it.
- Only ask what the rules, code, old system or data can't answer.
- After each batch, restate any answer that could be read two ways, then ask what the answers opened up. Stop when nothing left changes the design.
- "Leave as a gap", "ask the client" and "not now" are answers: list them, and don't ask again or build for them.
- Settled areas aren't questions, and neither are permissions unless the feature is about them.

## 3. Attack the design

Before saving, try to break it, and take anything found back to step 2:

- Deleting or renaming either end of each link; a lookup row changed later; a locked or signed-off record; two people at once.
- Rows already there, and what an import brings: would they load under the new rules?
- What else reads it: exports and prints, copies, reports, and the systems under **Other readers** in `stack.md`.
- Is each rule **[DB]**, or **[App]** for a stated reason? Could leaving something out fail silently?
- What could be dropped? Check how often the case really happens.

## 4. Save

Write `support/plan/<feature>.md` (in plan mode, write the session's plan file and copy it there once out). Keep it short:

- **Context:** what it's for and why. Base commit (`git rev-parse --short HEAD`) and date.
- **Facts and decisions**, labelled as above.
- **Shape:** tables, rules with their tags, screens, what's reused, import effects and effects on other readers.
- **Phases:** each one a commit that works and deploys on its own, with how it's checked.
- **Open:** client questions, gaps left on purpose, what was dropped.

Link it from its backlog item, if there is one. `support/rules/` changes when a rule is built, not now. Show the plan and wait: don't commit it or start it unasked, and stay on the current branch.

When building starts later, compare the base commit with `HEAD` and recheck anything the changes touched. Use `db-rule` and `new-fragment` for the parts they cover.
