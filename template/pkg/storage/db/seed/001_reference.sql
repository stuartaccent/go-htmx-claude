-- Reference data the application code depends on.
--
-- Migrations are schema only -- they insert no rows. Every environment needs
-- this file (or equivalent rows from an import) applied after migrating, or
-- parts of the app will not work:
--   - app_settings must have its one row (protect_app_settings keeps it)
--
-- Idempotent: safe to re-run (`task db:seed`).

begin;

insert into app_settings default values
on conflict do nothing;

commit;
