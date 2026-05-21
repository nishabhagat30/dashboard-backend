-- name: AuthenticateUser :one
SELECT
    u.user_id,
    u.password,
    u.user_name,
    u.first_name,
    u.last_name,
    u.email,
    u.phone_number,
    u.company_id,
    u.is_password_set,
    u.role_name,
    u.location_id,
    c.company_name,
    c.display_name AS company_display_name
FROM users u
JOIN companies c ON u.company_id = c.company_id
WHERE u.user_name = $1
  AND u.is_deleted = FALSE
  AND u.is_active  = TRUE;

-- name: GetUserByUserName :one
SELECT user_id, password, user_name, role_name, company_id, is_active, is_deleted
FROM users
WHERE user_name = $1 AND is_deleted = FALSE;

-- name: ChangePassword :exec
UPDATE users
SET password = $1, is_password_set = TRUE, updated_at = CURRENT_TIMESTAMP
WHERE user_id = $2;

-- name: ResetPassword :exec
UPDATE users
SET password = $1, is_password_set = FALSE, updated_at = CURRENT_TIMESTAMP
WHERE user_id = $2;
