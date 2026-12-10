# Platform: users, audit, display, names

## Users and permissions

Code: `pkg/storage/db/migrations/000002_auth.up.sql`, `pkg/handlers/auth.go`, `pkg/handlers/user.go`, `pkg/auth/`, `pkg/ui/fragments/user/`.

- **Sign-in:** with an email and password. **[App]** (`handlers.SignIn`)
  - **One user per email,** whatever its case. **[DB]** (`auth_user_email_key`, `TestUsers`)
  - **Passwords:** 12 to 72 characters, stored only as a bcrypt hash. **[App]** (`forms.CheckPassword`, `auth.HashPassword`)
  - **Never audited:** the audit log ignores `password_hash`, and a password change alone logs nothing. **[DB]** (`TestUsers`)
  - **Wrong sign-in:** a wrong email and a wrong password get the same message, in the same time. **[App]** (`auth.CheckPassword`)
  - **Guessing:** 10 sign-in tries per IP address, then one every 6 seconds. Counted per app process. **[App]** (`router.limited`)
- **The first admin** is added from the command line: `go run . user add --admin --name … --email …`, which asks for the password. **[App]** (`cmd/user.go`)
- **Adding users:** an admin adds them (Users → Add User) with a name, email and first password. Name and email can't be changed afterwards. **[App]**
- **Changing a password:** a user changes their own on their profile, after giving the current one. An admin can set a new one on the user. **[App]**
  - A change while the user's own change is in flight doesn't get overwritten: theirs fails with "Wrong password". **[App]** (`ChangeUserPassword`)
- **Sessions:** the signed and encrypted session cookie holds the user's id and when their password last changed, for the cookie's lifetime (`session.max_age`). A password change ends every other session the user has; their own change keeps the one they made it from. **[App]** (`middleware.setCurrentUser`, `password_changed_at`)
- **New users:** they start active, with **no permissions**. **[DB]**
- **Inactive users:** they can't use the app. Session lookups only find active users. **[App]** (`GetSessionUser`)
  - The Users pages still list and open them, marked Inactive, so an admin can make them active again.
  - On a user, only Active, the permissions and the password are editable.
- **Never deleted:** a user who leaves is made inactive. Everything that records a user must refuse deleting them, so nothing they did is lost or loses its name. **[DB]** (every foreign key to `auth_user` is restrict or no action, `TestUserReferencesBlockDelete`) (No screen deletes users.)
- **Permissions:** a bitmask per user. **[App]**
  - A route can require one (`SiteAction.Permission`). Templates hide what a user can't do (`auth.CtxHasPerm`), but the server check is what counts.

| Permission | Allows |
|---|---|
| System Admin | The Admin section: the Users pages (list, detail and editing permissions), Settings and Business Rules |

## Business rules pages

- **Where:** Admin → Business Rules shows this folder, embedded in the binary, so it always matches the deployed code. The README is the overview, each other file a page.
- **Who:** System Admins only. Others don't see it in the nav and get a 403. **[App]** (`SiteAction.Permission`)
- **Left out:** files listed in `ruleHidden` (none yet). Links to other repo docs show as plain text. **[App]** (`handlers.RuleHandler`)

## Audit

- **Audited tables:** every table has an audit trigger that writes inserts, updates and deletes, with changed fields, to `audit.logged_actions`. **[DB]** (`000001_audit.up.sql`, `audit.audit_table(...)`)
  - Not audited: `schema_migrations`. `auth_user` ignores `last_login` and `updated_at`, so a sign-in alone logs nothing. `TestAuditCoverage` (`pkg/storage/db/rules/platform_test.go`) fails when a new table is neither audited nor added to that list.
- **Who:** each audit row records the signed-in app user's id in `application_user`, or nothing for work no user started (the seed, imports, hand-run SQL). **[App]** (the auth middleware puts the user on the request context, and the pool's `PrepareConn` hook sets `application.user_id` on every connection as it's acquired; no transaction per request)

## Request size

- **Up to 10 MB** for anything posted to the app. **[App]** (the body limit in `core.setupMiddleware`)

## Display

- **Dates:** shown with a four-digit year (`02 Jan 2006`), so old and far-off dates read unambiguously. **[App]** (`pkg/ui/format` layouts)

## Names and search

- **Names aren't blank or padded:** names can't be empty or start or end with spaces. **[DB]** (`check (name <> '' and name = btrim(name))` on each, e.g. `app_settings_site_name_not_blank`)
  - Every form trims what's typed before it's checked, so a name of spaces is simply missing. **[App]** (`utils.Bind`)
- **Natural sort:** codes and names that mix numbers and text sort naturally, e.g. `700` before `6001`, using the `numeric` collation (`collate numeric` on the column). **[DB]** (`TestNaturalSort`)
- **Search:** each space-separated word must match; `*` is a wildcard. Otherwise a word must match a whole value. `*` is the only wildcard: `%`, `_` and `\` are searched for literally. Only the first 10 words count, and a word's first 100 characters, so a search can't tie up the database. **[App]** (`utils.SearchTerms`)
