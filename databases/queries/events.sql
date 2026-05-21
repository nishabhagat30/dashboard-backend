-- name: CreateEvent :one
INSERT INTO events (
    company_id, location_id, event_name, description,
    event_date, start_time, end_time, venue,
    city, state, country, latitude, longitude,
    status, banner_image, created_by
) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16)
RETURNING event_id;

-- name: GetAllEvents :many
SELECT
    e.event_id, e.company_id, e.event_name, e.description,
    e.event_date, e.start_time, e.end_time, e.venue,
    e.city, e.state, e.country, e.status,
    e.banner_image, e.created_by, e.created_at, e.updated_at,
    e.location_id, l.location_name,
    c.company_name,
    COUNT(DISTINCT ld.lead_id) AS lead_count
FROM events e
LEFT JOIN locations l ON e.location_id = l.location_id
LEFT JOIN companies c ON e.company_id = c.company_id
LEFT JOIN leads ld ON e.event_id = ld.event_id AND ld.is_deleted = FALSE
WHERE e.is_deleted = FALSE
GROUP BY e.event_id, l.location_name, c.company_name
ORDER BY e.event_date DESC;

-- name: GetEventsByCompanyID :many
SELECT
    e.event_id, e.company_id, e.event_name, e.description,
    e.event_date, e.start_time, e.end_time, e.venue,
    e.city, e.state, e.country, e.status,
    e.banner_image, e.created_by, e.created_at, e.updated_at,
    e.location_id, l.location_name,
    COUNT(DISTINCT ld.lead_id) AS lead_count
FROM events e
LEFT JOIN locations l ON e.location_id = l.location_id
LEFT JOIN leads ld ON e.event_id = ld.event_id AND ld.is_deleted = FALSE
WHERE e.is_deleted = FALSE
  AND e.company_id = $1
GROUP BY e.event_id, l.location_name
ORDER BY e.event_date DESC;

-- name: GetEventByID :one
SELECT
    e.event_id, e.company_id, e.event_name, e.description,
    e.event_date, e.start_time, e.end_time, e.venue,
    e.city, e.state, e.country, e.latitude, e.longitude,
    e.status, e.banner_image, e.created_by,
    e.created_at, e.updated_at, e.location_id,
    l.location_name, c.company_name,
    COUNT(DISTINCT ld.lead_id) AS lead_count
FROM events e
LEFT JOIN locations l ON e.location_id = l.location_id
LEFT JOIN companies c ON e.company_id = c.company_id
LEFT JOIN leads ld ON e.event_id = ld.event_id AND ld.is_deleted = FALSE
WHERE e.event_id = $1 AND e.is_deleted = FALSE
GROUP BY e.event_id, l.location_name, c.company_name;

-- name: GetEventsByUserAssignment :many
SELECT
    e.event_id, e.company_id, e.event_name, e.description,
    e.event_date, e.start_time, e.end_time, e.venue,
    e.city, e.state, e.country, e.status,
    e.banner_image, e.location_id, l.location_name
FROM events e
JOIN event_assignments ea ON e.event_id = ea.event_id
LEFT JOIN locations l ON e.location_id = l.location_id
WHERE ea.user_id = $1
  AND e.is_deleted = FALSE
ORDER BY e.event_date DESC;

-- name: UpdateEvent :exec
UPDATE events
SET event_name = $1, description = $2, event_date = $3,
    start_time = $4, end_time = $5, venue = $6,
    city = $7, state = $8, country = $9,
    latitude = $10, longitude = $11, status = $12,
    banner_image = $13, location_id = $14,
    updated_at = CURRENT_TIMESTAMP
WHERE event_id = $15 AND is_deleted = FALSE;

-- name: UpdateEventStatus :exec
UPDATE events
SET status = $1, updated_at = CURRENT_TIMESTAMP
WHERE event_id = $2 AND is_deleted = FALSE;

-- name: DeleteEvent :exec
UPDATE events
SET is_deleted = TRUE, deleted_at = CURRENT_TIMESTAMP
WHERE event_id = $1;

-- name: GetTotalEventCount :one
SELECT COUNT(*) FROM events WHERE is_deleted = FALSE;

-- name: GetEventCountByCompanyID :one
SELECT COUNT(*) FROM events
WHERE company_id = $1 AND is_deleted = FALSE;

-- name: AssignUserToEvent :one
INSERT INTO event_assignments (event_id, user_id, assigned_by)
VALUES ($1,$2,$3)
ON CONFLICT (event_id, user_id) DO NOTHING
RETURNING assignment_id;

-- name: RemoveUserFromEvent :exec
DELETE FROM event_assignments
WHERE event_id = $1 AND user_id = $2;

-- name: GetAssignedUsersByEventID :many
SELECT u.user_id, u.first_name, u.last_name, u.user_name,
       u.email, u.phone_number, u.role_name,
       ea.created_at AS assigned_at
FROM event_assignments ea
JOIN users u ON ea.user_id = u.user_id
WHERE ea.event_id = $1 AND u.is_deleted = FALSE;
