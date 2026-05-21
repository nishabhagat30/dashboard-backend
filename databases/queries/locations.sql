-- name: CreateLocation :one
INSERT INTO locations (company_id, location_name, address, city, state, country, pincode, latitude, longitude)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
RETURNING location_id;

-- name: GetLocationsByCompanyID :many
SELECT location_id, company_id, location_name, address,
       city, state, country, pincode,
       latitude, longitude, is_active, created_at, updated_at
FROM locations
WHERE company_id = $1
ORDER BY location_name ASC;

-- name: GetLocationByID :one
SELECT location_id, company_id, location_name, address,
       city, state, country, pincode,
       latitude, longitude, is_active, created_at, updated_at
FROM locations
WHERE location_id = $1;

-- name: UpdateLocation :exec
UPDATE locations
SET location_name = $1, address = $2, city = $3, state = $4,
    country = $5, pincode = $6, latitude = $7, longitude = $8,
    updated_at = CURRENT_TIMESTAMP
WHERE location_id = $9;

-- name: DeleteLocation :exec
DELETE FROM locations WHERE location_id = $1;

-- name: GetAllLocations :many
SELECT l.location_id, l.company_id, l.location_name,
       l.city, l.state, l.country, l.is_active, l.created_at,
       c.company_name
FROM locations l
JOIN companies c ON l.company_id = c.company_id
ORDER BY l.created_at DESC;
