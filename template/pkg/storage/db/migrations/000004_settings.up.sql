begin;

-- One row: settings that apply across the whole app. Its id is always 1.
create table app_settings (
    id              smallint primary key default 1 check (id = 1),
    site_name       text not null default 'Boilerplate'
                    constraint app_settings_site_name_not_blank check (site_name <> '' and site_name = btrim(site_name)),
    support_email   text,
    created_at      timestamptz not null default clock_timestamp(),
    updated_at      timestamptz not null default clock_timestamp()
);

-- The one row is seeded and stays: readers expect it, so it's edited, never
-- deleted or truncated.
create function protect_app_settings() returns trigger as $$
begin
    raise exception 'app_settings keeps its one row: edit it instead'
        using errcode = 'check_violation', constraint = 'protect_app_settings';
end;
$$ language plpgsql;

create trigger protect_app_settings
    before delete or truncate on app_settings
    for each statement execute function protect_app_settings();

create trigger set_updated_at before update on app_settings for each row execute procedure set_updated_at();

select audit.audit_table('app_settings');

commit;
