# Settings

Code: `pkg/storage/db/migrations/000004_settings.up.sql`, `pkg/handlers/settings.go`, `pkg/ui/fragments/settings/`.

## Settings

- **One row:** `app_settings` has exactly one row, seeded, with id 1. **[Seed]** (`001_reference.sql`)
  - It can't be deleted or truncated, only edited. **[DB]** (`protect_app_settings`)
  - A second row is refused. **[DB]** (`app_settings_pkey` and its `id = 1` check)
- **Site name:** required, and not blank or padded with spaces. **[DB]** (`app_settings_site_name_not_blank`) The form trims what's typed, so a name of spaces is simply missing. **[App]** (`utils.Bind`)
- **Support email:** optional; when given, an email address. **[App]** (`forms.AppSettings`)
- **Who:** System Admins only, for the page and its edit dialog. Others don't see it in the nav and get a 403. **[App]** (`SiteAction.Permission`, the fragment's registration)
