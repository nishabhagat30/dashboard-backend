CREATE TABLE IF NOT EXISTS Companies (
    company_id   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    company_name VARCHAR(255) NOT NULL UNIQUE,
    display_name VARCHAR(255) NOT NULL,
    company_logo TEXT DEFAULT NULL,
    gst_number   TEXT DEFAULT NULL UNIQUE,
    address      TEXT DEFAULT NULL,
    contact_no   VARCHAR(20) DEFAULT NULL,
    website      TEXT DEFAULT NULL,
    is_active    BOOLEAN NOT NULL DEFAULT TRUE,
    is_deleted   BOOLEAN NOT NULL DEFAULT FALSE,
    deleted_at   TIMESTAMP DEFAULT NULL,
    created_at   TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at   TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_trigger WHERE tgname = 'update_company_timestamp'
    ) THEN
        CREATE TRIGGER update_company_timestamp
        BEFORE UPDATE ON Companies
        FOR EACH ROW EXECUTE FUNCTION update_timestamp();
    END IF;
END;
$$;

CREATE TABLE IF NOT EXISTS Locations (
    location_id   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id    UUID NOT NULL,
    location_name VARCHAR(255) NOT NULL,
    address       TEXT DEFAULT NULL,
    city          VARCHAR(100) DEFAULT NULL,
    state         VARCHAR(100) DEFAULT NULL,
    country       VARCHAR(100) DEFAULT NULL,
    pincode       VARCHAR(20) DEFAULT NULL,
    latitude      DOUBLE PRECISION DEFAULT NULL,
    longitude     DOUBLE PRECISION DEFAULT NULL,
    is_active     BOOLEAN NOT NULL DEFAULT TRUE,
    created_at    TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at    TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT uq_company_location_name UNIQUE (company_id, location_name),
    CONSTRAINT fk_location_company FOREIGN KEY (company_id) REFERENCES Companies(company_id) ON DELETE CASCADE
);

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_trigger WHERE tgname = 'update_location_timestamp'
    ) THEN
        CREATE TRIGGER update_location_timestamp
        BEFORE UPDATE ON Locations
        FOR EACH ROW EXECUTE FUNCTION update_timestamp();
    END IF;
END;
$$;
