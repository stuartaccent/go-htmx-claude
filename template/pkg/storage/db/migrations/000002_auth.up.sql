begin;


------------------------------------------------------------------------------------------------------------------------
-- functions
------------------------------------------------------------------------------------------------------------------------

create or replace function set_updated_at()
    returns trigger as
$$
begin
    NEW.updated_at = clock_timestamp();
    return NEW;
end;
$$ language plpgsql;

------------------------------------------------------------------------------------------------------------------------
-- tables
------------------------------------------------------------------------------------------------------------------------



create table auth_user
(
    id                  bigserial                   primary key,
    name                varchar(200)                not null,
    email               varchar(255)                not null,
    -- bcrypt; never shown, never audited
    password_hash       text                        not null,
    permissions         bigint                      not null default 0,
    is_active           boolean                     not null default true,
    -- a session started before this has ended (middleware.setCurrentUser)
    password_changed_at timestamp with time zone    not null default clock_timestamp(),
    last_login          timestamp with time zone,
    created_at          timestamp with time zone    not null default clock_timestamp(),
    updated_at          timestamp with time zone    not null default clock_timestamp(),
    constraint auth_user_name_not_blank check (name <> '' and name = btrim(name))
);

-- One user per email, whatever its case.
create unique index auth_user_email_key on auth_user (lower(email));


------------------------------------------------------------------------------------------------------------------------
-- triggers
------------------------------------------------------------------------------------------------------------------------


create trigger set_updated_at
    before update
    on auth_user
    for each row
execute procedure set_updated_at();


------------------------------------------------------------------------------------------------------------------------
-- audit triggers
------------------------------------------------------------------------------------------------------------------------


-- A sign-in alone, or a password change alone, logs nothing, and the log
-- never keeps a hash.
select audit.audit_table('auth_user', true, true, array ['updated_at', 'last_login', 'password_hash', 'password_changed_at']);

commit;