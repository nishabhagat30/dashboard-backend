CREATE TABLE IF NOT EXISTS Roles (
    role_name    RoleNames NOT NULL UNIQUE PRIMARY KEY,
    role_description TEXT NOT NULL,
    display_name TEXT NOT NULL,
    created_at   TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at   TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_trigger WHERE tgname = 'update_role_timestamp'
    ) THEN
        CREATE TRIGGER update_role_timestamp
        BEFORE UPDATE ON Roles
        FOR EACH ROW EXECUTE FUNCTION update_timestamp();
    END IF;
END;
$$;

-- Seed default roles
INSERT INTO Roles (role_name, role_description, display_name) VALUES
    ('super.admin',  'Super administrator with all privileges',    'Super Admin'),
    ('event.admin',  'Admin who manages events and team users',    'Event Admin'),
    ('event.user',   'Field user who captures lead data at events','Event User')
ON CONFLICT (role_name) DO NOTHING;
