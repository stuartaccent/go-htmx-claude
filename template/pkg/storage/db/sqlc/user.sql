-- name: GetUser :one
-- For the admin pages, which must open inactive users too, to reactivate them.
SELECT *
FROM auth_user
WHERE id = $1
LIMIT 1;

-- name: GetSessionUser :one
-- The signed-in user, on every request. An inactive user can't use the app,
-- so no row.
SELECT *
FROM auth_user
WHERE id = $1
  AND is_active;

-- name: GetSignInUser :one
-- Sign-in: the active user with this email, whatever its case.
SELECT *
FROM auth_user
WHERE lower(email) = lower(@email)
  AND is_active;

-- name: UpdateLastLogin :exec
UPDATE auth_user SET last_login = clock_timestamp() WHERE id = $1;

-- name: CreateUser :one
INSERT INTO auth_user (name, email, password_hash, permissions)
VALUES (@name, @email, @password_hash, @permissions)
RETURNING *;

-- name: SetUserPassword :one
-- An admin's new password for a user: ends every session they have.
UPDATE auth_user
SET password_hash = @password_hash, password_changed_at = clock_timestamp()
WHERE id = @id
RETURNING password_changed_at;

-- name: ChangeUserPassword :one
-- The user's own change, after checking their current password against
-- @checked_hash: no row if it changed since, even mid-change (the update
-- waits for it, then re-checks), so it can't undo an admin's new password.
UPDATE auth_user
SET password_hash = @password_hash, password_changed_at = clock_timestamp()
WHERE id = @id
  AND password_hash = @checked_hash
RETURNING password_changed_at;

-- name: UpdateUserPermissions :exec
UPDATE auth_user SET permissions = $1 WHERE id = $2;

-- name: GetUsers :many
SELECT *
FROM auth_user
WHERE cardinality(array[@terms::text[]]) = 0
OR (
    SELECT bool_and(name ilike term OR email ilike term)
    FROM unnest(array[@terms::text[]]) AS term
)
ORDER BY name
LIMIT sqlc.narg(max_rows)::int;

-- name: UpdateUser :exec
UPDATE auth_user
SET is_active = $1
WHERE id = $2;
