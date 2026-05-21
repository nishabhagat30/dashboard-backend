-- name: GetDashboardSummary :one
SELECT
    (SELECT COUNT(*) FROM companies WHERE is_deleted = FALSE)          AS total_companies,
    (SELECT COUNT(*) FROM users    WHERE is_deleted = FALSE)           AS total_users,
    (SELECT COUNT(*) FROM events   WHERE is_deleted = FALSE)           AS total_events,
    (SELECT COUNT(*) FROM leads    WHERE is_deleted = FALSE)           AS total_leads;

-- name: GetDashboardSummaryByCompany :one
SELECT
    (SELECT COUNT(*) FROM users  WHERE company_id = $1 AND is_deleted = FALSE) AS total_users,
    (SELECT COUNT(*) FROM events WHERE company_id = $1 AND is_deleted = FALSE) AS total_events,
    (SELECT COUNT(*) FROM leads  WHERE company_id = $1 AND is_deleted = FALSE) AS total_leads;

-- ─── Event-wise visitor (lead) count ───────────────────────────────────────────
-- name: GetLeadCountPerEvent :many
SELECT
    e.event_id, e.event_name, e.event_date, e.status,
    e.city, e.state,
    COUNT(l.lead_id) AS lead_count
FROM events e
LEFT JOIN leads l ON e.event_id = l.event_id AND l.is_deleted = FALSE
WHERE e.is_deleted = FALSE
  AND e.company_id = $1
GROUP BY e.event_id
ORDER BY e.event_date DESC;

-- ─── Location-wise lead analysis ───────────────────────────────────────────────
-- name: GetLeadCountPerLocation :many
SELECT
    loc.location_id, loc.location_name,
    loc.city, loc.state, loc.country,
    COUNT(l.lead_id) AS lead_count
FROM locations loc
LEFT JOIN leads l ON l.location_id = loc.location_id AND l.is_deleted = FALSE
WHERE loc.company_id = $1
GROUP BY loc.location_id
ORDER BY lead_count DESC;

-- ─── Lead source breakdown ─────────────────────────────────────────────────────
-- name: GetLeadSourceBreakdown :many
SELECT
    source,
    COUNT(*) AS count
FROM leads
WHERE company_id = $1 AND is_deleted = FALSE
GROUP BY source
ORDER BY count DESC;

-- ─── Time-wise leads (daily) ───────────────────────────────────────────────────
-- name: GetLeadsByDay :many
SELECT
    DATE(created_at) AS day,
    COUNT(*)         AS lead_count
FROM leads
WHERE company_id = $1
  AND is_deleted = FALSE
  AND created_at >= $2
  AND created_at <= $3
GROUP BY DATE(created_at)
ORDER BY day ASC;

-- ─── Time-wise leads (hourly for a single event) ──────────────────────────────
-- name: GetLeadsByHourForEvent :many
SELECT
    EXTRACT(HOUR FROM created_at)::INT AS hour,
    COUNT(*)                            AS lead_count
FROM leads
WHERE event_id = $1 AND is_deleted = FALSE
GROUP BY EXTRACT(HOUR FROM created_at)
ORDER BY hour ASC;

-- ─── Top events by lead count ─────────────────────────────────────────────────
-- name: GetTopEventsByLeads :many
SELECT
    e.event_id, e.event_name, e.event_date,
    e.city, e.state, e.status,
    COUNT(l.lead_id) AS lead_count
FROM events e
LEFT JOIN leads l ON e.event_id = l.event_id AND l.is_deleted = FALSE
WHERE e.is_deleted = FALSE
  AND e.company_id = $1
GROUP BY e.event_id
ORDER BY lead_count DESC
LIMIT $2;

-- ─── User productivity: leads captured per user ───────────────────────────────
-- name: GetLeadCountPerUser :many
SELECT
    u.user_id,
    u.first_name || ' ' || u.last_name AS full_name,
    u.user_name,
    COUNT(l.lead_id) AS lead_count
FROM users u
LEFT JOIN leads l ON l.captured_by = u.user_id AND l.is_deleted = FALSE
WHERE u.company_id = $1 AND u.is_deleted = FALSE
GROUP BY u.user_id
ORDER BY lead_count DESC;

-- ─── Event status summary ─────────────────────────────────────────────────────
-- name: GetEventStatusSummary :many
SELECT
    status,
    COUNT(*) AS count
FROM events
WHERE company_id = $1 AND is_deleted = FALSE
GROUP BY status;

-- ─── Recent leads (for admin feed) ────────────────────────────────────────────
-- name: GetRecentLeads :many
SELECT
    l.lead_id, l.visitor_name, l.visitor_email, l.visitor_phone,
    l.source, l.created_at,
    e.event_name,
    u.first_name || ' ' || u.last_name AS captured_by_name
FROM leads l
JOIN events e ON l.event_id = e.event_id
JOIN users  u ON l.captured_by = u.user_id
WHERE l.company_id = $1 AND l.is_deleted = FALSE
ORDER BY l.created_at DESC
LIMIT $2;
