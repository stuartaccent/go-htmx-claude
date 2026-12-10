# What an import has to check

Rules the app enforces (**[App]**) but the database doesn't, so data loaded by an import or by hand-run SQL can break them without an error. An import has to check each one itself, and report or fix what fails, before loading.

Every **[DB]** rule in the other files holds for an import too, and needs no entry here.

## Names

- **Names:** trim and normalise them before loading ([platform.md](platform.md#names-and-search)).

## Users

- **Passwords:** each user needs a bcrypt `password_hash` of a 12 to 72 character password, or they can't sign in ([platform.md](platform.md#users-and-permissions)).

## Settings

- **Support email:** must be an email address when given ([settings.md](settings.md#settings)).
