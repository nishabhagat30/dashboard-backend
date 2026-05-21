-- name: CreateLead :one
INSERT INTO leads (
    event_id, company_id, captured_by, location_id,
    visitor_name, visitor_email, visitor_phone,
    visitor_company, visitor_designation,
    source, raw_data,
    voice_note_url, visiting_card_url, qr_image_url,
    capture_latitude, capture_longitude, notes
) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17)
RETURNING lead_id;

-- name: GetLeadsByEventID :many
SELECT
    l.lead_id, l.event_id, l.company_id, l.captured_by,
    l.location_id, l.visitor_name, l.visitor_email,
    l.visitor_phone, l.visitor_company, l.visitor_designation,
    l.source, l.raw_data,
    l.voice_note_url, l.visiting_card_url, l.qr_image_url,
    l.capture_latitude, l.capture_longitude,
    l.notes, l.created_at, l.updated_at,
    u.first_name || ' ' || u.last_name AS captured_by_name,
    loc.location_name
FROM leads l
LEFT JOIN users u ON l.captured_by = u.user_id
LEFT JOIN locations loc ON l.location_id = loc.location_id
WHERE l.event_id = $1 AND l.is_deleted = FALSE
ORDER BY l.created_at DESC;

-- name: GetLeadsByCompanyID :many
SELECT
    l.lead_id, l.event_id, l.company_id, l.captured_by,
    l.location_id, l.visitor_name, l.visitor_email,
    l.visitor_phone, l.visitor_company, l.visitor_designation,
    l.source, l.created_at,
    e.event_name, loc.location_name,
    u.first_name || ' ' || u.last_name AS captured_by_name
FROM leads l
LEFT JOIN events e ON l.event_id = e.event_id
LEFT JOIN locations loc ON l.location_id = loc.location_id
LEFT JOIN users u ON l.captured_by = u.user_id
WHERE l.company_id = $1 AND l.is_deleted = FALSE
ORDER BY l.created_at DESC;

-- name: GetLeadByID :one
SELECT
    l.lead_id, l.event_id, l.company_id, l.captured_by,
    l.location_id, l.visitor_name, l.visitor_email,
    l.visitor_phone, l.visitor_company, l.visitor_designation,
    l.source, l.raw_data,
    l.voice_note_url, l.visiting_card_url, l.qr_image_url,
    l.capture_latitude, l.capture_longitude,
    l.notes, l.created_at, l.updated_at,
    e.event_name, loc.location_name,
    u.first_name || ' ' || u.last_name AS captured_by_name
FROM leads l
LEFT JOIN events e ON l.event_id = e.event_id
LEFT JOIN locations loc ON l.location_id = loc.location_id
LEFT JOIN users u ON l.captured_by = u.user_id
WHERE l.lead_id = $1 AND l.is_deleted = FALSE;

-- name: GetLeadsByUserID :many
SELECT
    l.lead_id, l.event_id, l.visitor_name, l.visitor_email,
    l.visitor_phone, l.source, l.created_at,
    e.event_name
FROM leads l
JOIN events e ON l.event_id = e.event_id
WHERE l.captured_by = $1 AND l.is_deleted = FALSE
ORDER BY l.created_at DESC;

-- name: UpdateLead :exec
UPDATE leads
SET visitor_name = $1, visitor_email = $2, visitor_phone = $3,
    visitor_company = $4, visitor_designation = $5,
    notes = $6, updated_at = CURRENT_TIMESTAMP
WHERE lead_id = $7 AND is_deleted = FALSE;

-- name: DeleteLead :exec
UPDATE leads
SET is_deleted = TRUE, deleted_at = CURRENT_TIMESTAMP
WHERE lead_id = $1;

-- name: GetTotalLeadsCount :one
SELECT COUNT(*) FROM leads WHERE is_deleted = FALSE;

-- name: GetLeadsCountByCompanyID :one
SELECT COUNT(*) FROM leads
WHERE company_id = $1 AND is_deleted = FALSE;

-- name: GetLeadsCountByEventID :one
SELECT COUNT(*) FROM leads
WHERE event_id = $1 AND is_deleted = FALSE;

-- name: GetLeadsCountBySource :many
SELECT source, COUNT(*) AS count
FROM leads
WHERE company_id = $1 AND is_deleted = FALSE
GROUP BY source;
