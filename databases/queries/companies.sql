-- name: CreateCompany :one
INSERT INTO companies (company_name, display_name, company_logo, gst_number, address, contact_no, website)
VALUES ($1,$2,$3,$4,$5,$6,$7)
RETURNING company_id;

-- name: GetAllCompanies :many
SELECT company_id, company_name, display_name, company_logo,
       gst_number, address, contact_no, website,
       is_active, is_deleted, created_at, updated_at
FROM companies
WHERE is_deleted = FALSE
ORDER BY company_name ASC;

-- name: GetCompanyByID :one
SELECT company_id, company_name, display_name, company_logo,
       gst_number, address, contact_no, website,
       is_active, created_at, updated_at
FROM companies
WHERE company_id = $1 AND is_deleted = FALSE;

-- name: UpdateCompany :exec
UPDATE companies
SET company_name = $1, display_name = $2, company_logo = $3,
    gst_number = $4, address = $5, contact_no = $6,
    website = $7, updated_at = CURRENT_TIMESTAMP
WHERE company_id = $8 AND is_deleted = FALSE;

-- name: UpdateCompanyStatus :exec
UPDATE companies
SET is_active = $1, updated_at = CURRENT_TIMESTAMP
WHERE company_id = $2 AND is_deleted = FALSE;

-- name: DeleteCompany :exec
UPDATE companies
SET is_deleted = TRUE, deleted_at = CURRENT_TIMESTAMP
WHERE company_id = $1;

-- name: CheckCompanyNameExists :one
SELECT COUNT(*) FROM companies
WHERE company_name = $1 AND is_deleted = FALSE;

-- name: GetCompanyCount :one
SELECT COUNT(*) FROM companies WHERE is_deleted = FALSE;
