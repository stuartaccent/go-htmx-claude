-- name: GetAppSettings :one
select *
from app_settings;

-- name: UpdateAppSettings :exec
update app_settings
set
    site_name = @site_name,
    support_email = @support_email;
