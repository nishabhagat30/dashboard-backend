-- name: CreateUser :one
INSERT INTO users (
    user_id, first_name, last_name, user_name,
    phone_number, email, password,
    company_id, location_id, role_name,
    language_preference, is_password_set, parent_user_id
) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)
RETURNING user_id;

-- name: GetAllUsers :many
SELECT
    u.user_id, u.first_name, u.last_name, u.user_name,
    u.phone_number, u.email, u.company_id, u.location_id,
    u.role_name, u.is_active, u.is_password_set, u.is_deleted,
    u.parent_user_id, u.language_preference, u.created_at,
    c.company_name
FROM users u
LEFT JOIN companies c ON u.company_id = c.company_id
WHERE u.is_deleted = FALSE
ORDER BY u.created_at DESC;

-- name: GetUsersByCompanyID :many
SELECT
    u.user_id, u.first_name, u.last_name, u.user_name,
    u.phone_number, u.email, u.role_name, u.is_active,
    u.is_password_set, u.location_id, u.parent_user_id,
    u.language_preference, u.created_at,
    l.location_name
FROM users u
LEFT JOIN locations l ON u.location_id = l.location_id
WHERE u.is_deleted = FALSE
  AND u.company_id = $1
ORDER BY u.created_at DESC;

-- name: GetUserByID :one
SELECT
    u.user_id, u.first_name, u.last_name, u.user_name,
    u.phone_number, u.email, u.company_id, u.location_id,
    u.role_name, u.is_active, u.is_password_set, u.parent_user_id,
    u.language_preference, u.created_at, u.updated_at,
    c.company_name, l.location_name
FROM users u
LEFT JOIN companies c ON u.company_id = c.company_id
LEFT JOIN locations l ON u.location_id = l.location_id
WHERE u.user_id = $1 AND u.is_deleted = FALSE;

-- name: UpdateUser :exec
UPDATE users
SET first_name = $1, last_name = $2, user_name = $3,
    phone_number = $4, email = $5,
    location_id = $6, role_name = $7,
    language_preference = $8, updated_at = CURRENT_TIMESTAMP
WHERE user_id = $9 AND is_deleted = FALSE;

-- name: UpdateUserRole :exec
UPDATE users
SET role_name = $1, updated_at = CURRENT_TIMESTAMP
WHERE user_id = $2 AND is_deleted = FALSE;

-- name: UpdateUserStatus :exec
UPDATE users
SET is_active = $1, updated_at = CURRENT_TIMESTAMP
WHERE user_id = $2 AND is_deleted = FALSE;

-- name: DeleteUser :exec
UPDATE users
SET is_deleted = TRUE, deleted_at = CURRENT_TIMESTAMP
WHERE user_id = $1;

-- name: CheckUserExists :one
SELECT COUNT(*) FROM users
WHERE user_name = $1 AND is_deleted = FALSE;

-- name: CheckUserEmailExists :one
SELECT COUNT(*) FROM users
WHERE email = $1 AND is_deleted = FALSE;

-- name: CheckUserPhoneExists :one
SELECT COUNT(*) FROM users
WHERE phone_number = $1 AND is_deleted = FALSE;

-- name: GetUserCountByCompanyID :one
SELECT COUNT(*) FROM users
WHERE company_id = $1 AND is_deleted = FALSE;
