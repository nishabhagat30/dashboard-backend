CREATE TABLE IF NOT EXISTS Users (
    user_id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    first_name           VARCHAR(100) NOT NULL,
    last_name            VARCHAR(100) NOT NULL,
    user_name            VARCHAR(100) NOT NULL UNIQUE,
    phone_number         VARCHAR(20) DEFAULT NULL UNIQUE,
    email                VARCHAR(255) DEFAULT NULL UNIQUE,
    password             VARCHAR(255) NOT NULL,
    company_id           UUID NOT NULL,
    location_id          UUID DEFAULT NULL,
    role_name            RoleNames NOT NULL DEFAULT 'event.user',
    parent_user_id       UUID DEFAULT NULL,
    language_preference  LanguagePreferences NOT NULL DEFAULT 'EN',
    is_password_set      BOOLEAN NOT NULL DEFAULT FALSE,
    is_active            BOOLEAN NOT NULL DEFAULT TRUE,
    is_deleted           BOOLEAN NOT NULL DEFAULT FALSE,
    deleted_at           TIMESTAMP DEFAULT NULL,
    created_at           TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at           TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT email_or_phone_required CHECK (NOT (phone_number IS NULL AND email IS NULL)),
    CONSTRAINT fk_user_company   FOREIGN KEY (company_id)    REFERENCES Companies(company_id) ON DELETE CASCADE,
    CONSTRAINT fk_user_location  FOREIGN KEY (location_id)   REFERENCES Locations(location_id) ON DELETE SET NULL,
    CONSTRAINT fk_user_role      FOREIGN KEY (role_name)     REFERENCES Roles(role_name),
    CONSTRAINT fk_user_parent    FOREIGN KEY (parent_user_id) REFERENCES Users(user_id) ON DELETE SET NULL
);

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_trigger WHERE tgname = 'update_user_timestamp'
    ) THEN
        CREATE TRIGGER update_user_timestamp
        BEFORE UPDATE ON Users
        FOR EACH ROW EXECUTE FUNCTION update_timestamp();
    END IF;
END;
$$;
